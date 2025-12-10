package xml

import (
	"encoding/xml"
	"fmt"

	"fsauth/pkg/types"
)

type Document struct {
	XMLName xml.Name `xml:"document"`
	Type    string   `xml:"type,attr"`
	Section Section  `xml:"section"`
}

type Section struct {
	Name        string  `xml:"name,attr"`
	Description string  `xml:"description,attr,omitempty"`
	Domain      *Domain `xml:"domain,omitempty"`
	Result      *Result `xml:"result,omitempty"`
}

type Domain struct {
	Name   string `xml:"name,attr"`
	Alias  string `xml:"alias,attr,omitempty"`
	Groups Groups `xml:"groups"`
}

type Groups struct {
	Group Group `xml:"group"`
}

type Group struct {
	Name  string `xml:"name,attr"`
	Users Users  `xml:"users"`
}

type Users struct {
	User []User `xml:"user"`
}

type User struct {
	ID        string    `xml:"id,attr"`
	Type      string    `xml:"type,attr,omitempty"`
	Params    Params    `xml:"params"`
	Variables Variables `xml:"variables"`
}

type Params struct {
	Param []Param `xml:"param"`
}

type Param struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type Variables struct {
	Variable []Variable `xml:"variable"`
}

type Variable struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type Result struct {
	Status string `xml:"status,attr"`
}

func GenerateDirectoryXML(userInfo *types.UserInfo, domain string, password string, debug bool) ([]byte, error) {
	doc := Document{
		Type: "freeswitch/xml",
		Section: Section{
			Name: "directory",
			Domain: &Domain{
				Name:  domain,
				Alias: "true",
				Groups: Groups{
					Group: Group{
						Name: "default",
						Users: Users{
							User: []User{
								{
									ID: userInfo.Extension,
									Params: Params{
										Param: []Param{
											{Name: "reverse-auth-pass", Value: password},
											{Name: "dial-string", Value: fmt.Sprintf("{leg_timeout=${call_timeout},uid=%s}${sofia_contact(*/${dialed_user}@${dialed_domain})}", userInfo.UserID)},
										},
									},
									Variables: Variables{
										Variable: []Variable{
											{Name: "domain", Value: domain},
											{Name: "uid", Value: userInfo.UserID},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	output, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}

	return append([]byte(xml.Header), output...), nil
}

func GenerateNotFoundXML(debug bool, debugMsg string) ([]byte, error) {
	doc := Document{
		Type: "freeswitch/xml",
		Section: Section{
			Name: "result",
			Result: &Result{
				Status: "not found",
			},
		},
	}

	output, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}

	result := []byte(xml.Header)
	if debug && debugMsg != "" {
		comment := fmt.Sprintf("<!-- Debug: %s -->\n", debugMsg)
		result = append(result, []byte(comment)...)
	}
	result = append(result, output...)

	return result, nil
}

func GenerateErrorXML(debug bool, message string) ([]byte, error) {
	doc := Document{
		Type: "freeswitch/xml",
		Section: Section{
			Name: "result",
			Result: &Result{
				Status: "not found",
			},
		},
	}

	output, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}

	result := []byte(xml.Header)
	if debug && message != "" {
		comment := fmt.Sprintf("<!-- Error: %s -->\n", message)
		result = append(result, []byte(comment)...)
	}
	result = append(result, output...)

	return result, nil
}
