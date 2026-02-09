package models

type JenkinsJob struct {
	Name         string               `json:"name"`
	URL          string               `json:"url"`
	Color        string               `json:"color"`
	Buildable    bool                 `json:"buildable"`
	LastBuild    *JenkinsBuild        `json:"lastBuild"`
	HealthReport []JenkinHealthReport `json:"healthReport"`
}

type JenkinsBuild struct {
	Number      int    `json:"number"`
	URL         string `json:"url"`
	Timestamp   int64  `json:"timestamp"`
	Result      string `json:"result"`
	Duration    int    `json:"duration"`
	DisplayName string `json:"displayName"`
}

type JenkinHealthReport struct {
	Description string `json:"description"`
	IconURL     string `json:"iconUrl"`
	Score       int    `json:"score"`
}

type JenkinsHealth struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}
