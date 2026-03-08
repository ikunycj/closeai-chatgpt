# closeai-chatgpt

## gpt镜像

### 配置文件
config.json
```json
{
  "chatgpt": {
    "mirror": {
      "address": ":80",
      "tls": {
        "enabled": false,
        "key": "./tls/key.pem",
        "cert": "./tls/cert.pem"
      },
      "tokens": {
        "token1": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6Ik1UaEVOVUpHTkVNMVFURTRNMEZCTWpkQ05UZzVNRFUxUlRVd1FVSkRNRU13UmtGRVFrRXpSZyJ9.eyJwd2RfYXV0aF90aW1lIjoxNzMxMTIyOTgxOTcwLCJzZXNzaW9uX2lkIjoibDFtd3Y3eTRwRUFrckhMUWd0dldJMXM4c1VsbjdjT2EiLCJodHRwczovL2FwaS5vcGVuYWkuY29tL3Byb2ZpbGUiOnsiZW1haWwiOiJ5Y2pydW5AZ21haWwuY29tIiwiZW1haWxfdmVyaWZpZWQiOnRydWV9LCJodHRwczovL2FwaS5vcGVuYWkuY29tL2F1dGgiOnsicG9pZCI6Im9yZy1jYWd1MXVFcWRvamttQnFHWjRKNUp3ZVgiLCJ1c2VyX2lkIjoidXNlci1KaWpPSjNLN0VQcnB0U0huNUU0azdRclAifSwiaXNzIjoiaHR0cHM6Ly9hdXRoMC5vcGVuYWkuY29tLyIsInN1YiI6Imdvb2dsZS1vYXV0aDJ8MTAwMTI3NzI0OTk3Njk1NDc4NTMyIiwiYXVkIjpbImh0dHBzOi8vYXBpLm9wZW5haS5jb20vdjEiLCJodHRwczovL29wZW5haS5vcGVuYWkuYXV0aDBhcHAuY29tL3VzZXJpbmZvIl0sImlhdCI6MTczMTEyMjk4MywiZXhwIjoxNzMxOTg2OTgzLCJzY29wZSI6Im9wZW5pZCBwcm9maWxlIGVtYWlsIG1vZGVsLnJlYWQgbW9kZWwucmVxdWVzdCBvcmdhbml6YXRpb24ucmVhZCBvcmdhbml6YXRpb24ud3JpdGUgb2ZmbGluZV9hY2Nlc3MiLCJhenAiOiJUZEpJY2JlMTZXb1RIdE45NW55eXdoNUU0eU9vNkl0RyJ9.1LgNhPbXgR-2tOut7UfZMEUGI9j6aM_Y2ul8E3_xeBtOmBmaHmD74a_lrQ-S6X98YG9-2ik10Zd4w8p1eQ5Jjq5Ly1fIqh8x7EMXd2FzEA-HZEuTNCKL8mM8ACkuH08XCCoV1JxcM3L8QOAlFxlgN8C51lfiNkKqgKEQmIC-rUEba9Ruem4Ja7vBSivhePXhqGjrODrvUfk-HqRlEGb4wi_B3t6pV6uJEDlrgbB7d4AtUi6w99UxH422pyt8T4t6h_LMRQdMOId51-7OueJOZGcNw8FIZfeKn2Z0s0qPHLJBTylqek77Q19GLoTaB8izBfh-4PUJbt2DyrJHEps5aA"
      }
    }
  }
}
```
### 构建项目(在linux上)
```bash
go build -o closeai-chatgpt main.go
``` 

### 执行(在linux上)
```bash
./closeai-chatgpt chatgpt --mirror
```

上面的配置文件的tokens参数是token映射，比如访问https://oai.253282.xyz?token=token1 ，会取映射的accessToken，如果
token参数是`eyJhbGciOi`认为是chatgpt的accessToken直接使用

### 记录
#### 聊天记录url
```
http://localhost:9000/backend-api/conversations?offset=0&limit=28&order=updated
```
