# readme
https://github.com/Nerzal/gocloak
github.com/chromedp/chromedp

## 安装
```
go run main.go # 开发
go build main.go # 构建

cd manifest/container # 容器目录
./build.bat # windows
./build.sh # linux
docker build -t beesoft/charge_backend:latest . # 构建镜像
docker run -itd --name beesoft_charge_backend -p 9403:9403 beesoft/charge_backend:latest
```

## init
```
go mod init beesoft.ink/application/charge
go get -u github.com/gofiber/fiber/v3
go get -u github.com/gofiber/template
go get -u github.com/spf13/viper
```

```
postgresql|timescaledb 时序|pgvector 向量
go get -u github.com/lib/pq
go get -u https://github.com/jackc/pgx

时序
go get github.com/influxdata/influxdb-client-go/v2@v2.12.0

向量
go get -u github.com/milvus-io/milvus-sdk-go/v2
```
