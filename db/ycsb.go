package db

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/binary"
	"io"
	"io/ioutil"
	"net/http"
	"strconv"
	"sync"

	"github.com/gitferry/bamboo/identity"
	"github.com/magiconair/properties"
	"github.com/pingcap/go-ycsb/pkg/ycsb"
)

type bambooDB struct {
	client *ycsbHTTPClient
}

type bambooCreator struct{}

func (c bambooCreator) Create(p *properties.Properties) (ycsb.DB, error) {
	httpAddrs := make(map[identity.NodeID]string)

	addrs := p.GetString("bamboo.addrs", "127.0.0.1:8070")
	nodeCount := p.GetInt("bamboo.node_count", 1)

	for i := 1; i <= nodeCount; i++ {
		id := identity.NewNodeID(i)
		if nodeCount == 1 {
			httpAddrs[id] = "http://" + addrs
		} else {
			httpAddrs[id] = "http://" + addrs + ":" + strconv.Itoa(8070+i-1)
		}
	}

	return &bambooDB{
		client: newYCSBHTTPClient(httpAddrs),
	}, nil
}

func (d *bambooDB) Close() error {
	return nil
}

func (d *bambooDB) InitThread(ctx context.Context, threadID int, threadCount int) context.Context {
	return ctx
}

func (d *bambooDB) CleanupThread(ctx context.Context) {}

func (d *bambooDB) Read(ctx context.Context, table string, key string, fields []string) (map[string][]byte, error) {
	k := stringToKey(key)
	v, err := d.client.Get(k)
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"value": v}, nil
}

func (d *bambooDB) Insert(ctx context.Context, table string, key string, values map[string][]byte) error {
	k := stringToKey(key)
	var v Value
	if val, ok := values["value"]; ok {
		v = val
	} else {
		for _, val := range values {
			v = val
			break
		}
	}
	return d.client.Put(k, v)
}

func (d *bambooDB) Update(ctx context.Context, table string, key string, values map[string][]byte) error {
	return d.Insert(ctx, table, key, values)
}

func (d *bambooDB) Delete(ctx context.Context, table string, key string) error {
	k := stringToKey(key)
	return d.client.Put(k, nil)
}

func (d *bambooDB) Scan(ctx context.Context, table string, startKey string, count int, fields []string) ([]map[string][]byte, error) {
	return nil, nil
}

func stringToKey(s string) Key {
	if i, err := strconv.Atoi(s); err == nil {
		return Key(i)
	}
	h := md5.Sum([]byte(s))
	return Key(int(binary.BigEndian.Uint32(h[:4])))
}

func init() {
	ycsb.RegisterDBCreator("bamboo", bambooCreator{})
}

type ycsbHTTPClient struct {
	httpAddrs map[identity.NodeID]string
	client    *http.Client
	mu        sync.Mutex
	cid       int
}

func newYCSBHTTPClient(httpAddrs map[identity.NodeID]string) *ycsbHTTPClient {
	return &ycsbHTTPClient{
		httpAddrs: httpAddrs,
		client:    &http.Client{},
	}
}

func (c *ycsbHTTPClient) Get(key Key) (Value, error) {
	c.mu.Lock()
	c.cid++
	c.mu.Unlock()

	for _, addr := range c.httpAddrs {
		url := addr + "/" + strconv.Itoa(int(key))
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			continue
		}
		req.Header.Set("Connection", "keep-alive")

		rep, err := c.client.Do(req)
		if err != nil {
			continue
		}
		defer rep.Body.Close()

		if rep.StatusCode == http.StatusOK {
			body, err := ioutil.ReadAll(rep.Body)
			if err != nil {
				continue
			}
			return body, nil
		}
	}
	return nil, nil
}

func (c *ycsbHTTPClient) Put(key Key, value Value) error {
	c.mu.Lock()
	c.cid++
	c.mu.Unlock()

	var wg sync.WaitGroup
	var lastErr error

	for id, addr := range c.httpAddrs {
		wg.Add(1)
		go func(nodeID int, httpAddr string) {
			defer wg.Done()
			url := httpAddr + "/" + strconv.Itoa(int(key)+nodeID)

			var body io.Reader
			method := http.MethodGet
			if value != nil {
				method = http.MethodPut
				body = bytes.NewBuffer(value)
			}

			req, err := http.NewRequest(method, url, body)
			if err != nil {
				lastErr = err
				return
			}
			req.Header.Set("Connection", "keep-alive")

			rep, err := c.client.Do(req)
			if err != nil {
				lastErr = err
				return
			}
			rep.Body.Close()
		}(id.Node(), addr)
	}

	wg.Wait()
	return lastErr
}
