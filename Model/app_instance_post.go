package model

type AppInstance struct {
    Name     string `json:"name"`
    NodeName string `json:"nodeName"`
    Type     string `json:"type"`
    Persist  bool   `json:"persist"`
}

// Constructor with default values
func NewAppInstance(name, nodeName string) *AppInstance {
    return &AppInstance{
        Name:     name,
        NodeName: nodeName,
        Type:     "USER",    // default value
        Persist:  false,     // default value
    }
}