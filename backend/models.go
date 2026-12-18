package main

type Profile struct {
	Country string `json:"owner_country" binding:"required,len=2,alpha,uppercase"`
	Domain  string `json:"email_domain" binding:"required,hostname_rfc1123,max=253"`
	Client  string `json:"registration_client" binding:"oneof=web mobile desktop"`
	Plan    string `json:"current_plan" binding:"oneof=free pro max"`
}
type Decision struct {
	Analyst string `json:"analyst" binding:"required,max=63"`
	Reason  string `json:"reason" binding:"required,max=500"`
}
