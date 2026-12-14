# Response Contract

Successful responses use `{success,status_code,code,message,data,meta,request_id}`. Errors use RFC 9457-compatible `application/problem+json` with `type,title,status,detail,success,code,errors,request_id`. `X-Request-ID` is returned on every request. Public messages never expose causes, stack traces, paths, database errors, credentials, or tokens. HTTP 204 responses have no body. Compatibility policy remains pending.
