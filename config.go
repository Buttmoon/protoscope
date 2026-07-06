package main

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	WebAddr        string
	ModbusAddr     string
	RawTCPAddr     string
	UDPAddr        string
	MQTTAddr       string
	RPCAddr        string
	GRPCAddr       string
	ModbusUpstream string
	HTTPUpstream   string
	StateFile      string
	RingSize       int
	UIDefaultLang  string
}

func LoadConfig() Config {
	return Config{
		WebAddr:        getenv("WEB_ADDR", ":8080"),
		ModbusAddr:     getenv("MODBUS_ADDR", ":1502"),
		RawTCPAddr:     getenv("TCP_SINK_ADDR", ":9000"),
		UDPAddr:        getenv("UDP_ADDR", ":9100"),
		MQTTAddr:       getenv("MQTT_ADDR", ":1883"),
		RPCAddr:        getenv("RPC_ADDR", ":7070"),
		GRPCAddr:       getenv("GRPC_ADDR", ":50051"),
		ModbusUpstream: getenv("MODBUS_UPSTREAM", ""),
		HTTPUpstream:   getenv("HTTP_UPSTREAM", ""),
		StateFile:      getenv("STATE_FILE", ""),
		RingSize:       getenvInt("RING_SIZE", 5000),
		UIDefaultLang:  getenv("UI_DEFAULT_LANG", "en"),
	}
}

func getenv(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func getenvInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
