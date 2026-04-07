package client

type Job struct {
	ID       string                   `json:"id"`
	Type     string                   `json:"type"`
	Status   string                   `json:"status"`
	Progress []map[string]interface{} `json:"progress"`
	Result   map[string]interface{}   `json:"result"`
}

type Site struct {
	ID            string                 `json:"id"`
	Status        string                 `json:"status"`
	Config        map[string]interface{} `json:"config"`
	SiteURL       string                 `json:"site_url"`
	AdminUser     string                 `json:"admin_user"`
	AdminPassword string                 `json:"admin_password"`
	Job           *Job                   `json:"job"`
}

type Domain struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Primary bool   `json:"primary"`
	SiteID  string `json:"site_id"`
	Job     *Job   `json:"job"`
}

type Backup struct {
	ID       string `json:"id"`
	SiteID   string `json:"site_id"`
	Status   string `json:"status"`
	Snapshot string `json:"snapshot"`
	Bytes    int64  `json:"bytes"`
	Created  string `json:"created"`
}

type SSHKey struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	PublicKey string `json:"public_key"`
	Created   string `json:"created"`
}

type Org struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type List[T any] struct {
	Object string `json:"object"`
	Data   []T    `json:"data"`
}
