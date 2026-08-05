go get google.golang.org/grpc

go get google.golang.org/protobuf

go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/*.proto

D:\PROJECTS\golang\projects\go-grpc-unary>go run ./server/main.go
2026/08/05 14:16:44 gRPC server listening at [::]:8888

------------------------------------------------------------------
D:\PROJECTS\golang\projects\go-grpc-unary\client>go run main.go
Creating a new person...
Person created: id:1 name:"John Wick" email:"john.wick@codeheim.io" phoneNumber:"123-456-7890"
Reading the person by ID...
Person details: id:1 name:"John Wick" email:"john.wick@codeheim.io" phoneNumber:"123-456-7890"
Updating the person's details...
Update response: Done!
Deleting the person by ID...
Delete response: Deleted!
