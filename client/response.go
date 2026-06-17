package client

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"strings"
)

const (
	TypeJSON    = "json"
	TypeWayBill = "wayBill"
	TypeInvoice = "invoice"
)

type RSResponse interface {
	Get(key string) interface{}
	GetResponse() map[string]interface{}
	GetStatusCode() int
	GetHeaders() map[string][]string
}

type Response struct {
	response   map[string]interface{}
	statusCode int
	headers    map[string][]string
}

var _ RSResponse = (*Response)(nil)

func NewResponse(response map[string]interface{}, statusCode int, headers map[string][]string) *Response {
	if response == nil {
		response = map[string]interface{}{}
	}
	if headers == nil {
		headers = map[string][]string{}
	}
	return &Response{response: response, statusCode: statusCode, headers: headers}
}

func FromHTTPResponse(resp *http.Response, respType string) (*Response, error) {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data map[string]interface{}
	switch respType {
	case TypeWayBill, TypeInvoice:
		cleaned := strings.NewReplacer("</soap:", "</", "<soap:", "<").Replace(string(body))
		data, err = xmlToMap([]byte(cleaned))
		if err != nil {
			return nil, err
		}
	default:
		if len(strings.TrimSpace(string(body))) > 0 {
			if err := json.Unmarshal(body, &data); err != nil {
				return nil, err
			}
		}
	}

	return NewResponse(data, resp.StatusCode, resp.Header), nil
}

func (r *Response) Get(key string) interface{} {
	if v, ok := r.response[key]; ok {
		return v
	}
	return nil
}

func (r *Response) GetResponse() map[string]interface{} {
	return r.response
}

func (r *Response) GetStatusCode() int {
	return r.statusCode
}

func (r *Response) GetHeaders() map[string][]string {
	return r.headers
}

type xmlNode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",any,attr"`
	Content  []byte     `xml:",chardata"`
	Children []xmlNode  `xml:",any"`
}

func xmlToMap(data []byte) (map[string]interface{}, error) {
	var root xmlNode
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	value := nodeToValue(root)
	if m, ok := value.(map[string]interface{}); ok {
		return m, nil
	}

	return map[string]interface{}{}, nil
}

func nodeToValue(n xmlNode) interface{} {
	m := map[string]interface{}{}

	if len(n.Attrs) > 0 {
		attrs := map[string]interface{}{}
		for _, a := range n.Attrs {
			attrs[a.Name.Local] = a.Value
		}
		m["@attributes"] = attrs
	}

	groups := map[string][]interface{}{}
	order := []string{}
	for _, c := range n.Children {
		if _, seen := groups[c.XMLName.Local]; !seen {
			order = append(order, c.XMLName.Local)
		}
		groups[c.XMLName.Local] = append(groups[c.XMLName.Local], nodeToValue(c))
	}
	for _, name := range order {
		values := groups[name]
		if len(values) == 1 {
			m[name] = values[0]
		} else {
			m[name] = values
		}
	}

	text := strings.TrimSpace(string(n.Content))
	if len(m) == 0 {
		if text == "" {
			return map[string]interface{}{}
		}
		return text
	}
	return m
}
