// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package fetch

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// ErrNoOpenCopy is a DOI with no open-access copy draft can download. draft
// never fetches from behind a paywall; the user downloads the paper and
// passes the file.
var ErrNoOpenCopy = errors.New("no open-access copy is known")

// ErrNotPDF is a response that is not a PDF.
var ErrNotPDF = errors.New("the address did not answer with a PDF")

// Default endpoints.
const (
	ArXivPDF    = "https://arxiv.org/pdf/"
	OpenAlexAPI = "https://api.openalex.org"
	// PMCFiles is PubMed Central's open-access collection. Its own pages
	// answer a program with a check for people instead of the PDF.
	PMCFiles = "https://pmc-oa-opendata.s3.amazonaws.com"
)

// recordLimit bounds an OpenAlex record: it is kilobytes.
const recordLimit = 4 << 20

// RequestTimeout bounds one request, body included: a large PDF on a slow
// link takes minutes, a stalled server forever.
const RequestTimeout = 10 * time.Minute

// Client fetches remote sources into a directory.
type Client struct {
	// HTTP is the client used; nil means one that refuses private
	// addresses (see Public). Tests that serve from loopback set their
	// own through NewClient.
	HTTP *http.Client
	// UserAgent names the tool, never the person running it.
	UserAgent string
	// ArXiv, OpenAlex and PMC are the endpoints; "" means the public ones.
	ArXiv, OpenAlex, PMC string
	// MaxBytes bounds a download; 0 means pdf.MaxSourceBytes, the most
	// draft will read from any source.
	MaxBytes int64
}

// NewClient is a Client whose HTTP client dials only addresses allow
// accepts, resolved with lookup (nil means the system resolver).
func NewClient(userAgent string, allow func(netip.Addr) bool, lookup Lookup) *Client {
	if lookup == nil {
		lookup = systemLookup
	}
	return &Client{HTTP: newHTTPClient(allow, lookup, RequestTimeout), UserAgent: userAgent}
}

// Fetched is a source downloaded to disk.
type Fetched struct {
	Path   string // where it was saved
	URL    string // the address its bytes came from; see publicAddress
	SHA256 string
}

// Fetch downloads the PDF r names into dir, as <slug>-<sha8>.pdf, and
// returns where it went. A file already there under that name is the same
// bytes, so it is replaced with identical ones.
func (c *Client) Fetch(ctx context.Context, r Remote, dir string) (Fetched, error) {
	addrs, err := c.pdfURLs(ctx, r)
	if err != nil {
		return Fetched{}, err
	}
	addr, body, final, err := c.firstPDF(ctx, addrs)
	if err != nil {
		return Fetched{}, err
	}
	sum := sha256.Sum256(body)
	digest := hex.EncodeToString(sum[:])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Fetched{}, err
	}
	dest := filepath.Join(dir, slug(r)+"-"+digest[:8]+".pdf")
	if err := atomicfile.Write(dest, body, 0o644); err != nil {
		return Fetched{}, err
	}
	return Fetched{Path: dest, URL: publicAddress(addr, final), SHA256: digest}, nil
}

// firstPDF downloads the first of addrs that answers with a PDF, and returns
// the address asked and the one that answered. If none does, the error is the
// first one's: the copy that was thought best.
func (c *Client) firstPDF(ctx context.Context, addrs []string) (asked string, body []byte, final string, err error) {
	for _, addr := range addrs {
		body, final, e := c.get(ctx, addr, c.maxBytes())
		if e == nil && !bytes.HasPrefix(body, []byte("%PDF-")) {
			e = fmt.Errorf("%s: %w", redacted(final), ErrNotPDF)
		}
		if e == nil {
			return addr, body, final, nil
		}
		err = cmp.Or(err, e)
	}
	return "", nil, "", err
}

// pdfURLs is where the PDF r names may be, best first.
func (c *Client) pdfURLs(ctx context.Context, r Remote) ([]string, error) {
	switch r.Kind {
	case KindArXiv:
		return []string{or(c.ArXiv, ArXivPDF) + r.ID}, nil
	case KindDOI:
		return c.openAccessPDFs(ctx, r.ID)
	}
	return []string{r.ID}, nil
}

// location is a place OpenAlex knows a copy of a work at.
type location struct {
	Open bool   `json:"is_oa"`
	PDF  string `json:"pdf_url"`
	Page string `json:"landing_page_url"`
}

// openAccessPDFs asks OpenAlex where the open-access copies of doi are.
func (c *Client) openAccessPDFs(ctx context.Context, doi string) ([]string, error) {
	body, _, err := c.get(ctx, or(c.OpenAlex, OpenAlexAPI)+"/works/doi:"+url.PathEscape(doi), recordLimit)
	if err != nil {
		return nil, fmt.Errorf("looking up doi:%s: %w", doi, err)
	}
	var rec struct {
		Best      location   `json:"best_oa_location"`
		Locations []location `json:"locations"`
	}
	if err := json.Unmarshal(body, &rec); err != nil {
		return nil, fmt.Errorf("looking up doi:%s: %w", doi, err)
	}
	rec.Best.Open = true
	var out []string
	for _, l := range append([]location{rec.Best}, rec.Locations...) {
		if at := c.copyAt(l); at != "" && !slices.Contains(out, at) {
			out = append(out, at)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("doi:%s: %w; download it yourself and pass the file", doi, ErrNoOpenCopy)
	}
	return out, nil
}

// pmcID is a PubMed Central number in the address of one of its pages.
var pmcID = regexp.MustCompile(`^https://(?:pmc\.ncbi\.nlm\.nih\.gov|www\.ncbi\.nlm\.nih\.gov/pmc)/articles/(PMC\d+)`)

// copyAt is the address of the PDF at l, or "" when it is not open or names
// none.
func (c *Client) copyAt(l location) string {
	if !l.Open {
		return ""
	}
	if m := pmcID.FindStringSubmatch(or(l.PDF, l.Page)); m != nil {
		return or(c.PMC, PMCFiles) + "/" + m[1] + ".1/" + m[1] + ".1.pdf"
	}
	return l.PDF
}

// get fetches addr over HTTPS and returns its body, at most limit bytes,
// and the address it finally came from.
func (c *Client) get(ctx context.Context, addr string, limit int64) ([]byte, string, error) {
	u, err := url.Parse(addr)
	if err != nil {
		return nil, "", err
	}
	if u.Scheme != "https" {
		return nil, "", fmt.Errorf("%s: %w", u.Redacted(), ErrNotHTTPS)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	final := resp.Request.URL.String()
	if resp.StatusCode != http.StatusOK {
		return nil, final, fmt.Errorf("%s answered %s", resp.Request.URL.Host, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, final, err
	}
	if int64(len(body)) > limit {
		return nil, final, fmt.Errorf("%s: larger than %d bytes", redacted(final), limit)
	}
	return body, final, nil
}

func (c *Client) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return Guarded()
}

func (c *Client) maxBytes() int64 {
	if c.MaxBytes > 0 {
		return c.MaxBytes
	}
	return pdf.MaxSourceBytes
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// publicAddress is the address to record for a document asked for at one
// address and answered from another. The record is published with the article,
// so it holds no name or password, and no query a redirect added: that is a
// session's code or the signature of an address that opens for one reader.
func publicAddress(asked, final string) string {
	a, errA := url.Parse(asked)
	f, errF := url.Parse(final)
	if errA != nil || errF != nil {
		return ""
	}
	if f.RawQuery != "" && f.RawQuery != a.RawQuery {
		f = a
	}
	f.User = nil
	return f.String()
}

// redacted drops a URL's credentials before it reaches a message.
func redacted(s string) string {
	if u, err := url.Parse(s); err == nil {
		return u.Redacted()
	}
	return s
}

// unsafeName is anything a file name should not carry.
var unsafeName = regexp.MustCompile(`[^a-z0-9.]+`)

// maxSlug bounds the readable part of a fetched file's name.
const maxSlug = 60

// slug is a file-name-safe label for r: the kind and identifier, or for a
// URL the last part of its path, else its host.
func slug(r Remote) string {
	label := r.Kind + "-" + r.ID
	if r.Kind == KindURL {
		label = urlLabel(r.ID)
	}
	s := strings.Trim(unsafeName.ReplaceAllString(strings.ToLower(label), "-"), "-.")
	if len(s) > maxSlug {
		s = strings.TrimRight(s[:maxSlug], "-.")
	}
	if s == "" {
		return "source"
	}
	return s
}

func urlLabel(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	base := strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path))
	if base == "" || base == "." || base == "/" {
		return u.Hostname()
	}
	return base
}
