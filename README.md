### 更新模块api
```text
// 根目录下执行
goctl api go -api api/user.api -dir api/user
```

### 更新模块rpc
```text
// 根目录下执行
goctl rpc protoc rpc/user/user.proto --go_out=rpc/user --go-grpc_out=rpc/user --zrpc_out=rpc/user
```