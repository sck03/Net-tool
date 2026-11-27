// Package domain contains data and invariants, with no infrastructure dependencies.
package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const Version = "0.2.0-review.26"

func ID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

// Fixed precision preserves chronological order when persisted as indexed text.
func Now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z") }
func Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

type Endpoint struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Fingerprint   string `json:"fingerprint"`
	LegacySSH     bool   `json:"legacySSH,omitempty"`
	SerialPort    string `json:"serialPort"`
	Baud          int    `json:"baud"`
	DataBits      int    `json:"dataBits"`
	StopBits      int    `json:"stopBits"`
	Parity        string `json:"parity"`
	FlowControl   string `json:"flowControl"`
	CredentialRef string `json:"credentialRef"`
}
type Device struct {
	ID                  string     `json:"id"`
	Name                string     `json:"name"`
	Group               string     `json:"group"`
	Platform            string     `json:"platform"`
	Endpoints           []Endpoint `json:"endpoints"`
	ProtectedInterfaces []string   `json:"protectedInterfaces"`
	Identity            *Identity  `json:"identity,omitempty"`
	CreatedAt           string     `json:"createdAt"`
}
type Credentials struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	PrivateKey string `json:"privateKey"`
	Passphrase string `json:"passphrase"`
}
type Identity struct {
	Vendor   string `json:"vendor"`
	Model    string `json:"model"`
	OS       string `json:"os"`
	Software string `json:"software"`
	Serial   string `json:"serial"`
	Mode     string `json:"mode"`
}
type Capability struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"`
}
type Interface struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Enabled     bool     `json:"enabled"`
	Mode        string   `json:"mode"`
	AccessVLAN  int      `json:"accessVlan"`
	PVID        int      `json:"pvid"`
	Allowed     []int    `json:"allowed"`
	IPv4        string   `json:"ipv4"`
	Protected   bool     `json:"protected"`
	Unknown     []string `json:"unknown"`
}
type Route struct {
	Prefix  string `json:"prefix"`
	NextHop string `json:"nextHop"`
}
type State struct {
	Sysname    string               `json:"sysname"`
	Interfaces map[string]Interface `json:"interfaces"`
	VLANs      map[int]string       `json:"vlans"`
	Routes     []Route              `json:"routes"`
	SSHUsers   []string             `json:"sshUsers"`
	SSHEnabled bool                 `json:"sshEnabled"`
	Unknown    []string             `json:"unknown"`
}
type ConfigFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
	Raw    string `json:"raw"`
}
type Snapshot struct {
	ID           string     `json:"id"`
	DeviceID     string     `json:"deviceId"`
	Identity     Identity   `json:"identity"`
	At           string     `json:"at"`
	Raw          string     `json:"raw"`
	StartupRaw   string     `json:"startupRaw"`
	Main         ConfigFile `json:"main"`
	Backup       ConfigFile `json:"backup"`
	State        State      `json:"state"`
	Complete     bool       `json:"complete"`
	Problems     []string   `json:"problems"`
	Fingerprint  string     `json:"fingerprint"`
	RestoreScope string     `json:"restoreScope"`
}

// SnapshotSummary is the history read model, deliberately excluding all
// configuration text, parsed resources, and device identity details.
type SnapshotSummary struct {
	ID       string `json:"id"`
	DeviceID string `json:"deviceId"`
	At       string `json:"at"`
	Complete bool   `json:"complete"`
}

// Page uses an opaque string cursor so JavaScript never rounds a SQLite revision.
type Page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"`
}
type VLANChange struct {
	ID     int     `json:"id"`
	Name   *string `json:"name,omitempty"`
	Delete bool    `json:"delete"`
}
type InterfaceChange struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Enabled     *bool   `json:"enabled,omitempty"`
	Mode        *string `json:"mode,omitempty"`
	AccessVLAN  *int    `json:"accessVlan,omitempty"`
	PVID        *int    `json:"pvid,omitempty"`
	AddVLANs    []int   `json:"addVlans,omitempty"`
	RemoveVLANs []int   `json:"removeVlans,omitempty"`
	IPv4        *string `json:"ipv4,omitempty"`
}
type RouteChange struct {
	Route
	Delete bool `json:"delete"`
}
type SSHIntent struct {
	Username       string `json:"username"`
	SecretRef      string `json:"secretRef"`
	ManagementHost string `json:"managementHost"`
	Fingerprint    string `json:"fingerprint"`
}
type Intent struct {
	Sysname    *string           `json:"sysname,omitempty"`
	VLANs      []VLANChange      `json:"vlans,omitempty"`
	Interfaces []InterfaceChange `json:"interfaces,omitempty"`
	Routes     []RouteChange     `json:"routes,omitempty"`
	SSH        *SSHIntent        `json:"ssh,omitempty"`
}
type Reply struct {
	Pattern string `json:"pattern"`
	Answer  string `json:"answer"`
}
type Step struct {
	Command   string  `json:"command"`
	SecretRef string  `json:"secretRef,omitempty"`
	Replies   []Reply `json:"replies,omitempty"`
	Purpose   string  `json:"purpose"`
	Effect    string  `json:"effect"`
}
type Diff struct {
	Resource string `json:"resource"`
	Before   string `json:"before"`
	After    string `json:"after"`
}
type Plan struct {
	ID             string   `json:"id"`
	DeviceID       string   `json:"deviceId"`
	SnapshotID     string   `json:"snapshotId"`
	Identity       Identity `json:"identity"`
	ProfileVersion string   `json:"profileVersion"`
	Epoch          int      `json:"epoch"`
	SessionID      string   `json:"sessionId"`
	Kind           string   `json:"kind"`
	At             string   `json:"at"`
	Intent         Intent   `json:"intent"`
	Diff           []Diff   `json:"diff"`
	Steps          []Step   `json:"steps"`
	Warnings       []string `json:"warnings"`
	Required       []string `json:"required"`
	Executable     bool     `json:"executable"`
	BlockReason    string   `json:"blockReason"`
	Digest         string   `json:"digest"`
}

func (p *Plan) Seal()                    { p.Digest = ""; p.Digest = Hash(p) }
func (p Plan) ValidDigest(d string) bool { p.Seal(); return d != "" && p.Digest == d }

type Event struct {
	Sequence int    `json:"sequence"`
	At       string `json:"at"`
	Stage    string `json:"stage"`
	Step     int    `json:"step"`
	Message  string `json:"message"`
	Effect   string `json:"effect"`
}
type Job struct {
	SaveRequested       bool     `json:"saveRequested"`
	ID                  string   `json:"id"`
	PlanID              string   `json:"planId"`
	DeviceID            string   `json:"deviceId"`
	RequestID           string   `json:"requestId"`
	Kind                string   `json:"kind"`
	Status              string   `json:"status"`
	Applied             string   `json:"applied"`
	Verified            string   `json:"verified"`
	Persisted           string   `json:"persisted"`
	At                  string   `json:"at"`
	FinishedAt          string   `json:"finishedAt"`
	Error               string   `json:"error"`
	Recovery            string   `json:"recovery"`
	AfterSnapshotID     string   `json:"afterSnapshotId"`
	EvidenceSnapshotIDs []string `json:"evidenceSnapshotIds,omitempty"`
	Events              []Event  `json:"events"`
	EventCount          int      `json:"eventCount"`
}

func (j *Job) Event(stage string, step int, message, effect string) {
	j.EventCount = max(j.EventCount, len(j.Events)) + 1
	j.Events = append(j.Events, Event{j.EventCount, Now(), stage, step, message, effect})
	j.Status = stage
}
func ValidText(s string, max int) bool {
	return len(s) <= max && !strings.ContainsAny(s, ";?\"'\\") && !strings.Contains(s, "${") && !strings.ContainsFunc(s, unicode.IsControl)
}

var NamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,31}$`)
var serialPortPattern = regexp.MustCompile(`^(COM[1-9][0-9]*|/dev/[A-Za-z0-9_./-]+)$`)

func ValidateDevice(d Device) error {
	if strings.TrimSpace(d.Name) == "" || !ValidText(d.Name, 80) || !ValidText(d.Group, 80) {
		return fmt.Errorf("设备名称或分组无效")
	}
	if !NamePattern.MatchString(d.Platform) {
		return fmt.Errorf("系统标识无效")
	}
	if len(d.Endpoints) == 0 || len(d.Endpoints) > 8 {
		return fmt.Errorf("需要 1–8 个接入端点")
	}
	for _, e := range d.Endpoints {
		switch e.Kind {
		case "sim":
		case "ssh":
			if strings.TrimSpace(e.Host) == "" || len(e.Host) > 253 || strings.ContainsAny(e.Host, " /\\\t\r\n") || e.Port < 1 || e.Port > 65535 {
				return fmt.Errorf("SSH 地址或端口无效")
			}
		case "serial":
			if !serialPortPattern.MatchString(e.SerialPort) || e.Baud < 300 || e.Baud > 921600 || e.DataBits < 5 || e.DataBits > 8 || (e.StopBits != 1 && e.StopBits != 2) {
				return fmt.Errorf("串口参数无效")
			}
			if e.Parity != "none" && e.Parity != "odd" && e.Parity != "even" {
				return fmt.Errorf("不支持该校验方式")
			}
			if e.FlowControl != "none" {
				return fmt.Errorf("当前串口实现仅支持无流控")
			}
		default:
			return fmt.Errorf("未知接入类型")
		}
	}
	return nil
}
func ValidateIntent(i Intent) error {
	if len(i.VLANs) > 4094 || len(i.Interfaces) > 512 || len(i.Routes) > 4096 {
		return fmt.Errorf("单次意图超过资源数量上限")
	}
	if i.Sysname != nil && !NamePattern.MatchString(*i.Sysname) {
		return fmt.Errorf("系统名须为 1–32 位字母、数字、点、下划线或连字符，并以字母开头")
	}
	vlan := func(v int) bool { return v >= 1 && v <= 4094 }
	seen := map[string]bool{}
	for _, v := range i.VLANs {
		k := fmt.Sprint("vlan", v.ID)
		if !vlan(v.ID) || seen[k] {
			return fmt.Errorf("VLAN 无效或重复")
		}
		seen[k] = true
		if v.Name != nil && *v.Name != "" && !NamePattern.MatchString(*v.Name) {
			return fmt.Errorf("VLAN 名称无效")
		}
		if v.Delete && v.ID == 1 {
			return fmt.Errorf("不能删除缺省 VLAN 1")
		}
		if v.Delete && v.Name != nil {
			return fmt.Errorf("删除 VLAN 不能同时指定名称")
		}
	}
	for _, p := range i.Interfaces {
		if seen["if"+p.Name] {
			return fmt.Errorf("接口意图重复")
		}
		seen["if"+p.Name] = true
		if p.Description != nil && !ValidText(*p.Description, 80) {
			return fmt.Errorf("描述含控制字符或超出 80 字节")
		}
		if p.Mode != nil && *p.Mode != "access" && *p.Mode != "trunk" {
			return fmt.Errorf("端口模式无效")
		}
		for _, v := range []*int{p.AccessVLAN, p.PVID} {
			if v != nil && !vlan(*v) {
				return fmt.Errorf("VLAN 须为 1–4094")
			}
		}
		if len(p.AddVLANs) > 4094 || len(p.RemoveVLANs) > 4094 {
			return fmt.Errorf("Trunk VLAN 列表超过 4094 项")
		}
		// Bounded membership validates both lists without concatenating them or
		// repeatedly scanning the opposite list in each vendor's planner.
		var memberships [4095]bool
		for _, values := range [][]int{p.AddVLANs, p.RemoveVLANs} {
			for _, v := range values {
				if !vlan(v) || memberships[v] {
					return fmt.Errorf("Trunk VLAN 无效、重复或同时添加和移除")
				}
				memberships[v] = true
			}
		}
		if p.IPv4 != nil && *p.IPv4 != "" {
			a, err := netip.ParsePrefix(*p.IPv4)
			if err != nil || !a.Addr().Is4() || a.Bits() == 0 || a.Addr().IsUnspecified() || a.Addr().IsMulticast() {
				return fmt.Errorf("IPv4 接口须使用有效地址/前缀，如 192.0.2.1/24")
			}
		}
	}
	routes := make(map[Route]struct{}, len(i.Routes))
	for _, r := range i.Routes {
		p, err := netip.ParsePrefix(r.Prefix)
		if err != nil || !p.Addr().Is4() || p != p.Masked() {
			return fmt.Errorf("路由目的须为规范 IPv4 网络前缀")
		}
		n, err := netip.ParseAddr(r.NextHop)
		if err != nil || !n.Is4() || n.IsUnspecified() || n.IsMulticast() {
			return fmt.Errorf("路由下一跳无效")
		}
		if _, duplicate := routes[r.Route]; duplicate {
			return fmt.Errorf("路由意图重复")
		}
		routes[r.Route] = struct{}{}
	}
	if i.SSH != nil {
		if !NamePattern.MatchString(i.SSH.Username) || i.SSH.SecretRef == "" {
			return fmt.Errorf("SSH 账户和秘密引用必填")
		}
		ip, err := netip.ParseAddr(i.SSH.ManagementHost)
		if err != nil || !ip.Is4() || i.SSH.Fingerprint == "" {
			return fmt.Errorf("开局必须提供管理 IPv4 地址及核对后的 SSH 指纹")
		}
	}
	return nil
}
