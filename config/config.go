package config

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	//"github.com/gitferry/bamboo/crypto"
	"github.com/gitferry/bamboo/identity"
	"github.com/gitferry/bamboo/log"
	"github.com/gitferry/bamboo/transport"
)

var configFile = flag.String("config", "config.json", "Configuration file for bamboo replica. Defaults to config.json.")

type FairOrderingConfig struct {
	Algorithm    string  `json:"algorithm"`
	NReplicas    int     `json:"n_replicas"`
	F            int     `json:"f"`
	TxIntervalMs int     `json:"tx_interval_ms"`
	MaxDelayMs   int     `json:"max_delay_ms"`
	Seed         int64   `json:"seed"`
	Gamma        float64 `json:"gamma"`
	Phi          float64 `json:"phi"`
}

type Config struct {
	Addrs     map[identity.NodeID]string `json:"address"`
	HTTPAddrs map[identity.NodeID]string `json:"http_address"`

	Policy    string  `json:"policy"`
	Threshold float64 `json:"threshold"`

	Thrifty        bool               `json:"thrifty"`
	BufferSize     int                `json:"buffer_size"`
	ChanBufferSize int                `json:"chan_buffer_size"`
	MultiVersion   bool               `json:"multiversion"`
	Timeout        int                `json:"timeout"`
	ByzNo          int                `json:"byzNo"`
	BSize          int                `json:"bsize"`
	Fixed          bool               `json:"fixed"`
	Benchmark      Bconfig            `json:"benchmark"`
	Delta          int                `json:"delta"`
	Pprof          bool               `json:"pprof"`
	MaxRound       int                `json:"maxRound"`
	Strategy       string             `json:"strategy"`
	PayloadSize    int                `json:"payload_size"`
	Master         identity.NodeID    `json:"master"`
	Delay          int                `json:"delay"`
	DErr           int                `json:"derr"`
	MemSize        int                `json:"memsize"`
	Slow           int                `json:"slow"`
	Crash          int                `json:"crash"`
	FairOrdering   FairOrderingConfig `json:"fair_ordering"`

	hasher string
	signer string

	n int
}

type Bconfig struct {
	T            int
	N            int
	K            int
	Throttle     int
	Concurrency  int
	Distribution string

	Conflicts int
	Min       int

	Mu    float64
	Sigma float64
	Move  bool
	Speed int
}

var Configuration Config

func init() {
	Configuration = MakeDefaultConfig()
}

func GetConfig() Config {
	return Configuration
}

func GetTimer() time.Duration {
	return time.Duration(time.Duration(Configuration.Timeout) * time.Millisecond)
}

func Simulation() {
	*transport.Scheme = "chan"
}

func MakeDefaultConfig() Config {
	return Config{
		Policy:         "consecutive",
		Threshold:      3,
		BufferSize:     1024,
		ChanBufferSize: 1024,
		MultiVersion:   false,
		hasher:         "sha3_256",
		signer:         "ECDSA_P256",
		FairOrdering: FairOrderingConfig{
			Algorithm:    "none",
			NReplicas:    4,
			F:            1,
			TxIntervalMs: 10,
			MaxDelayMs:   50,
			Seed:         0,
			Gamma:        1.0,
			Phi:          0.1,
		},
	}
}

func (c Config) IDs() []identity.NodeID {
	ids := make([]identity.NodeID, 0)
	for id := range c.Addrs {
		ids = append(ids, id)
	}
	return ids
}

func (c Config) N() int {
	return c.n
}

func (c Config) GetHashScheme() string {
	return c.hasher
}

func (c Config) GetSignatureScheme() string {
	return c.signer
}

func (c Config) String() string {
	config, err := json.Marshal(c)
	if err != nil {
		log.Error(err)
		return ""
	}
	return string(config)
}

func (c *Config) Load() {
	file, err := os.Open(*configFile)
	if err != nil {
		log.Fatal(err)
	}
	decoder := json.NewDecoder(file)
	err = decoder.Decode(c)
	if err != nil {
		log.Fatal(err)
	}

	ip_file, err := os.Open("ips.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer ip_file.Close()

	scanner := bufio.NewScanner(ip_file)
	i := 1
	for scanner.Scan() {
		id := identity.NewNodeID(i)
		port := strconv.Itoa(3734 + i)
		addr := "tcp://" + scanner.Text() + ":" + port
		portHttp := strconv.Itoa(8069 + i)
		addrHttp := "http://" + scanner.Text() + ":" + portHttp
		c.Addrs[id] = addr
		c.HTTPAddrs[id] = addrHttp
		i++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}

	c.n = len(c.Addrs)
}

func (c Config) Save() error {
	file, err := os.Create(*configFile)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	return encoder.Encode(c)
}

func (c Config) IsByzantine(id identity.NodeID) bool {
	return c.ByzNo >= id.Node()
}
