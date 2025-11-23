build:
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ./output/writer_service ./cmd

debug_function_name := WriterTest
prod_function_name := Writer
# prod_function_name := DoctorONew

deploy_lambda_aliyun:
	./deploy-aliyun.sh

deploy_lambda_aliyun_prod_writer:
	./deploy-aliyun-prod-writer.sh

deploy_lambda_aliyun_prod_zz:
	./deploy-aliyun-prod-zz.sh

deploy_zz_test:
	./zizhuan-test.sh

deploy_aliyun_preview_writer:
	./deploy-aliyun-preview-writer.sh

create_api:
	goctl api go --api ./api/all.api --dir . --home $HOME/.goctl-response_type

api_json:
	goctl api plugin -plugin goctl-swagger="swagger -filename writer.json"  -api ./api/all.api  -dir ./doc

doc:
	goctl api plugin -plugin goctl-swagger="swagger -filename writer.json"  -api ./api/all.api  -dir ./doc 
	scp ./doc/writer.json sentry:/tmp
	ssh sentry mkdir -p /opt/services/appbase/doc
	ssh sentry cp /tmp/writer.json /opt/services/appbase/doc/writer.json
	ssh sentry sudo docker rm -f appbase-swagger-ui
	ssh sentry "cd /opt/services/appbase && docker run -d -p 8085:8080 \
		--name appbase-swagger-ui \
        -e API_URL="" \
        -e URLS="[{ url: '/doc/consult.json', name: 'Consult API'}, { url: '/doc/user.json', name: 'AppBase API'}, { url: '/doc/writer.json', name: 'Writer API'}]" \
        -v $PWD/doc:/usr/share/nginx/html/doc \
        docker.m.daocloud.io/swaggerapi/swagger-ui"