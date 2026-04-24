package corren

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type ContractType   string
type ContractStatus string
type AssetCategory  string

const (
	Murabaha   ContractType = "MURABAHA"
	Mudarabah  ContractType = "MUDARABAH"
	Musharakah ContractType = "MUSHARAKAH"
	Ijara      ContractType = "IJARA"
	Sukuk      ContractType = "SUKUK"
	QardHassan ContractType = "QARD_HASSAN"
)

const (
	Pending   ContractStatus = "PENDING"
	Active    ContractStatus = "ACTIVE"
	Completed ContractStatus = "COMPLETED"
	Cancelled ContractStatus = "CANCELLED"
)

type Script struct {
	Plain      string                 `json:"plain"`
	Vars       map[string]interface{} `json:"vars"`
	ContractID string                 `json:"contract_id,omitempty"`
}

type ShariaContract struct {
	ID        string                 `json:"id"`
	Type      ContractType           `json:"type"`
	Status    ContractStatus         `json:"status,omitempty"`
	Parties   map[string]string      `json:"parties"`
	Terms     map[string]interface{} `json:"terms"`
	AaoifiFAS string                 `json:"aaoifi_fas,omitempty"`
	CreatedAt string                 `json:"created_at,omitempty"`
	UpdatedAt string                 `json:"updated_at,omitempty"`
}

type ShariaCertificate struct {
	ID         string `json:"id"`
	ContractID string `json:"contract_id"`
	TxID       int64  `json:"txid"`
	Constraint string `json:"constraint"`
	Result     string `json:"result"`
	IssuedAt   string `json:"issued_at"`
	Authority  string `json:"authority"`
}

type AssetEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Precision   int    `json:"precision"`
	Category    string `json:"category"`
	AaoifiClass string `json:"aaoifi_class,omitempty"`
}

type CorrenError struct {
	Message string
	Status  int
}

func (e *CorrenError) Error() string {
	return fmt.Sprintf("corren error [%d]: %s", e.Status, e.Message)
}

type Client struct {
	baseURL string
	ledger  string
	http    *http.Client
	apiKey  string
}

func NewClient(baseURL, ledger string, opts ...Option) *Client {
	c := &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		ledger:  ledger,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

type Option func(*Client)

func WithAPIKey(key string) Option {
	return func(c *Client) { c.apiKey = key }
}

func (c *Client) url(path string) string {
	return fmt.Sprintf("%s/%s%s", c.baseURL, c.ledger, path)
}

func (c *Client) req(method, path string, body, out interface{}) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.url(path), r)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var raw struct {
		OK  bool            `json:"ok"`
		Err string          `json:"err,omitempty"`
		Raw json.RawMessage `json:"-"`
	}

	all, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(all, &raw); err != nil {
		return err
	}
	if !raw.OK {
		return &CorrenError{Message: raw.Err, Status: resp.StatusCode}
	}
	if out != nil {
		return json.Unmarshal(all, out)
	}
	return nil
}

// ── Scripts ──────────────────────────────────────────────────────────────────

func (c *Client) Execute(s Script) error {
	return c.req("POST", "/script", s, nil)
}

// ExecuteFile charge un fichier .farl et l'exécute avec les variables fournies.
func (c *Client) ExecuteFile(path string, vars map[string]interface{}, contractID string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read script file %s: %w", path, err)
	}
	return c.Execute(Script{
		Plain:      string(b),
		Vars:       vars,
		ContractID: contractID,
	})
}

// ── Contracts ─────────────────────────────────────────────────────────────────

func (c *Client) CreateContract(contract ShariaContract) (ShariaContract, error) {
	var out struct {
		Contract ShariaContract `json:"contract"`
	}
	err := c.req("POST", "/contracts", contract, &out)
	return out.Contract, err
}

func (c *Client) GetContracts() ([]ShariaContract, error) {
	var out struct {
		Cursor struct {
			Data []ShariaContract `json:"data"`
		} `json:"cursor"`
	}
	err := c.req("GET", "/contracts", nil, &out)
	return out.Cursor.Data, err
}

func (c *Client) GetContract(id string) (ShariaContract, error) {
	var out struct {
		Contract ShariaContract `json:"contract"`
	}
	err := c.req("GET", "/contracts/"+id, nil, &out)
	return out.Contract, err
}

func (c *Client) SetContractStatus(id string, status ContractStatus) error {
	return c.req("PATCH", "/contracts/"+id+"/status", map[string]string{"status": string(status)}, nil)
}

// ── Certificates ──────────────────────────────────────────────────────────────

func (c *Client) GetCertificates(contractID string) ([]ShariaCertificate, error) {
	var out struct {
		Certificates []ShariaCertificate `json:"certificates"`
	}
	err := c.req("GET", "/certificates?contract_id="+contractID, nil, &out)
	return out.Certificates, err
}

// ── Assets ────────────────────────────────────────────────────────────────────

func (c *Client) RegisterAsset(a AssetEntry) error {
	return c.req("POST", "/assets", a, nil)
}

func (c *Client) GetAssets() ([]AssetEntry, error) {
	var out struct {
		Assets []AssetEntry `json:"assets"`
	}
	err := c.req("GET", "/assets", nil, &out)
	return out.Assets, err
}
