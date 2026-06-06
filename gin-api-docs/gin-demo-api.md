# gin-demo API 文档

## 通用说明

服务地址：

http://localhost:8080

接口统一返回格式：

{
  "code": 0,
  "msg": "success",
  "data": {}
}

如果接口需要登录，需要在请求头中携带 JWT：

Authorization: Bearer <token>

---

## 1. 用户注册

接口：

POST /api/register

说明：

注册新用户。

请求头：

Content-Type: application/json

请求体：

{
  "username": "chill",
  "password": "123456",
  "nickname": "ccc"
}

curl 示例：

curl -X POST "http://localhost:8080/api/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "tom",
    "password": "123456",
    "nickname": "Tom"
  }'

---

## 2. 用户登录

接口：

POST /api/login

说明：

用户登录，成功后返回 token。

请求头：

Content-Type: application/json

请求体：

{
  "username": "jerry",
  "password": "123456"
}

curl 示例：

curl -X POST "http://localhost:8080/api/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "jerry",
    "password": "123456"
  }'

---

## 3. 获取个人信息

接口：

GET /api/profile

说明：

获取当前登录用户信息。

是否需要登录：

需要 JWT。

请求头：

Authorization: Bearer <token>

curl 示例：

curl "http://localhost:8080/api/profile" \
  -H "Authorization: Bearer <token>"

---

## 4. 修改个人信息

接口：

PUT /api/profile

说明：

修改当前登录用户资料。

是否需要登录：

需要 JWT。

请求头：

Content-Type: application/json
Authorization: Bearer <token>

请求体：

{
  "nickname": "zzj",
  "age": 24
}

curl 示例：

curl -X PUT "http://localhost:8080/api/profile" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "nickname": "zzj",
    "age": 24
  }'

---

## 5. 分页查询用户列表

接口：

GET /api/users

说明：

分页查询用户列表。

是否需要登录：

需要 JWT。

请求参数：

page：页码，例如 1
page_size：每页数量，例如 10

请求头：

Authorization: Bearer <token>

curl 示例：

curl "http://localhost:8080/api/users?page=1&page_size=10" \
  -H "Authorization: Bearer <token>"

---

## 6. 删除用户

接口：

DELETE /api/users/:id

说明：

根据用户 ID 删除用户。

是否需要登录：

需要 JWT。

路径参数：

id：用户 ID

curl 示例：

curl -X DELETE "http://localhost:8080/api/users/2" \
  -H "Authorization: Bearer <token>"