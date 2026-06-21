package api

type CheckRequest struct {
    URLs    []string `json:"urls"`
    Options Options  `json:"options"`
}

type Options struct {
    Concurrency int `json:"concurrency"`
    TimeoutMS   int `json:"timeout_ms"`
}
