package model
/*
struct 是 Go 用来把多个字段放在一起的类型。
这里的 Post 就像你在 Java 里写过的 DTO
*/
type Post struct {
    Id      string `json:"id"`
    User    string `json:"user"`
    Message string `json:"message"`
    Url     string `json:"url"`
    Type    string `json:"type"`
}

type User struct {
    Username string `json:"username"`
    Password string `json:"password"`
    Age      int64  `json:"age"`
    Gender   string `json:"gender"`
}