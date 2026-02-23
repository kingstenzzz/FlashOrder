package bamboo

import (
	"bufio"
	"bytes"
	"context"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/magiconair/properties"
	"github.com/pingcap/go-ycsb/pkg/ycsb"
)

const (
	httpClientID  = "Id"
	httpCommandID = "Cid"
)

type bambooDB struct {
	client *httpClient
}

type bambooCreator struct{}

func (c bambooCreator) Create(p *properties.Properties) (ycsb.DB, error) {
	addrs := p.GetString("bamboo.addrs", "")
	if addrs == "" {
		// 从 ips.txt 读取地址
		addrs = loadAddrsFromIpsFile()
	}
	return &bambooDB{
		client: newHTTPClient(addrs),
	}, nil
}

func loadAddrsFromIpsFile() string {
	file, err := os.Open("ips.txt")
	if err != nil {
		return "127.0.0.1:8070"
	}
	defer file.Close()

	var addrs []string
	scanner := bufio.NewScanner(file)
	i := 1
	for scanner.Scan() {
		ip := strings.TrimSpace(scanner.Text())
		if ip == "" {
			continue
		}
		port := 8069 + i
		addrs = append(addrs, ip+":"+strconv.Itoa(port))
		i++
	}

	if len(addrs) == 0 {
		return "127.0.0.1:8070"
	}
	return strings.Join(addrs, ",")
}

func (d *bambooDB) Close() error {
	return nil
}

func (d *bambooDB) InitThread(ctx context.Context, threadID int, threadCount int) context.Context {
	return ctx
}

func (d *bambooDB) CleanupThread(ctx context.Context) {}

func (d *bambooDB) Read(ctx context.Context, table string, key string, fields []string) (map[string][]byte, error) {
	v, err := d.client.Get(key)
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"value": v}, nil
}

func (d *bambooDB) Insert(ctx context.Context, table string, key string, values map[string][]byte) error {
	var v []byte
	if val, ok := values["value"]; ok {
		v = val
	} else {
		for _, val := range values {
			v = val
			break
		}
	}
	return d.client.Put(key, v)
}

func (d *bambooDB) Update(ctx context.Context, table string, key string, values map[string][]byte) error {
	return d.Insert(ctx, table, key, values)
}

func (d *bambooDB) Delete(ctx context.Context, table string, key string) error {
	return d.client.Put(key, nil)
}

func (d *bambooDB) Scan(ctx context.Context, table string, startKey string, count int, fields []string) ([]map[string][]byte, error) {
	return nil, nil
}

func init() {
	ycsb.RegisterDBCreator("bamboo", bambooCreator{})
}

type httpClient struct {
	addrs  []string
	client *http.Client
	cid    int64
}

func newHTTPClient(addrs string) *httpClient {
	parts := strings.Split(addrs, ",")
	addresses := make([]string, len(parts))
	for i, p := range parts {
		addresses[i] = "http://" + strings.TrimSpace(p)
	}
	if len(addresses) == 0 {
		addresses = []string{"http://127.0.0.1:8070"}
	}
	return &httpClient{
		addrs: addresses,
		client: &http.Client{
			Timeout: 30 * time.Second, // 增加超时时间
		},
	}
}

func (c *httpClient) nextCID() int {
	return int(atomic.AddInt64(&c.cid, 1))
}

func (c *httpClient) Get(key string) ([]byte, error) {
	cid := c.nextCID()
	url := c.addrs[0] + "/" + key
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(httpClientID, "ycsb")
	req.Header.Set(httpCommandID, strconv.Itoa(cid))
	req.Header.Set("Connection", "keep-alive")

	rep, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer rep.Body.Close()

	if rep.StatusCode == http.StatusOK {
		return ioutil.ReadAll(rep.Body)
	}
	return nil, nil
}

func (c *httpClient) Put(key string, value []byte) error {
	cid := c.nextCID()

	var wg sync.WaitGroup
	var lastErr error
	var mu sync.Mutex

	for i, addr := range c.addrs {
		wg.Add(1)
		go func(idx int, addr string) {
			defer wg.Done()
			url := addr + "/" + strconv.Itoa(stringToKey(key)+idx+1)

			var body *bytes.Buffer
			method := http.MethodGet
			if value != nil {
				method = http.MethodPut
				body = bytes.NewBuffer(value)
			}

			var req *http.Request
			var err error
			if body != nil {
				req, err = http.NewRequest(method, url, body)
			} else {
				req, err = http.NewRequest(method, url, nil)
			}
			if err != nil {
				mu.Lock()
				lastErr = err
				mu.Unlock()
				return
			}
			req.Header.Set(httpClientID, "ycsb")
			req.Header.Set(httpCommandID, strconv.Itoa(cid))
			req.Header.Set("Connection", "keep-alive")

			rep, err := c.client.Do(req)
			if err != nil {
				mu.Lock()
				lastErr = err
				mu.Unlock()
				return
			}
			rep.Body.Close()
		}(i, addr)
	}
	wg.Wait()
	return lastErr
}

func stringToKey(s string) int {
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	return 0
}
