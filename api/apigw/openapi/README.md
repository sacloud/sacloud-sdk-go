APIゲートウェイのOpenAPI定義は以下のページで公開されています。

https://manual.sakura.ad.jp/api/cloud/apigw/

APIゲートウェイのOpenAPI定義は単体としては正しく記述されていると認識しておりますが、我々の側で `ogen` の制約により一部の機能が正しく生成されないため、必要に応じて定義を加工して利用しています。

- `"properties": null` で `ogen` が混乱するためこの記述は削っています
- `"writeOnly": true` に `ogen` が対応していないため、必要に応じて削っています
- discriminatorのない `oneOf` においては `ogen` のサポートが弱く、状況に応じて書き換えています
- 逆に空配列を返しうる箇所には `oneOf` を明示的に補っています
- プロパティや配列要素の型はOpenAPIとしては必須ではないのですが、 `ogen` では省略してしまうと `jx.Raw` 型にマッピングされてしまい取り扱いが困難なので、必要に応じて `"type":` を補っています

```patch
diff --git a/api/apigw/openapi/openapi.json b/api/apigw/openapi/openapi.json
index 1f797949..90efefee 100644
--- a/api/apigw/openapi/openapi.json
+++ b/api/apigw/openapi/openapi.json
@@ -1,7 +1,7 @@
 {
   "openapi": "3.0.3",
   "info": {
-    "version": "2.1.0",
+    "version": "2.1.0+patched@sdk",
     "title": "API Gateway 正式版 APIドキュメント",
     "contact": {
       "name": "SAKURA internet Inc."
@@ -98,6 +98,7 @@
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "services": {
                           "type": "array",
@@ -282,6 +283,7 @@
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "route": {
                           "$ref": "#/components/schemas/RouteDetail"
@@ -334,6 +336,7 @@
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "routes": {
                           "type": "array",
@@ -385,11 +388,13 @@
             "content": {
               "application/json": {
                 "schema": {
+                  "type": "object",
                   "required": [
                     "apigw"
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "route": {
                           "$ref": "#/components/schemas/RouteDetail"
@@ -560,11 +565,13 @@
             "content": {
               "application/json": {
                 "schema": {
+                  "type": "object",
                   "required": [
                     "apigw"
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "routeAuthorization": {
                           "$ref": "#/components/schemas/RouteAuthorizationDetailResponse"
@@ -652,11 +659,13 @@
             "content": {
               "application/json": {
                 "schema": {
+                  "type": "object",
                   "required": [
                     "apigw"
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "requestTransformation": {
                           "$ref": "#/components/schemas/RequestTransformation"
@@ -747,11 +756,13 @@
             "content": {
               "application/json": {
                 "schema": {
+                  "type": "object",
                   "required": [
                     "apigw"
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "responseTransformation": {
                           "$ref": "#/components/schemas/ResponseTransformation"
@@ -1069,6 +1080,7 @@
           "content": {
             "application/json": {
               "schema": {
+                "type": "array",
                 "items": {
                   "$ref": "#/components/schemas/UserGroupDetailUpdate"
                 }
@@ -1489,7 +1501,6 @@
                   "properties": {
                     "apigw": {
                       "type": "object",
-                      "properties": null,
                       "$ref": "#/components/schemas/DomainDTO"
                     }
                   }
@@ -1890,6 +1901,7 @@
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "plans": {
                           "type": "array",
@@ -2166,11 +2178,13 @@
             "content": {
               "application/json": {
                 "schema": {
+                  "type": "object",
                   "required": [
                     "apigw"
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "oidcs": {
                           "type": "array",
@@ -2219,11 +2233,13 @@
             "content": {
               "application/json": {
                 "schema": {
+                  "type": "object",
                   "required": [
                     "apigw"
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "oidc": {
                           "$ref": "#/components/schemas/OidcDetail"
@@ -2867,8 +2883,6 @@
               "bucketName",
               "endpoint",
               "region",
-              "accessKeyID",
-              "secretAccessKey",
               "useDocumentIndex"
             ]
           }
@@ -3117,8 +3131,7 @@
           },
           {
             "required": [
-              "userName",
-              "password"
+              "userName"
             ]
           }
         ]
@@ -3163,7 +3176,6 @@
           {
             "required": [
               "key",
-              "secret",
               "algorithm"
             ]
           }
@@ -3195,8 +3207,7 @@
           },
           {
             "required": [
-              "userName",
-              "secret"
+              "userName"
             ]
           }
         ]
@@ -3335,50 +3346,32 @@
                 "example": "certificateName"
               },
               "rsa": {
-                "type": "object",
-                "description": "RSA証明書情報",
-                "allOf": [
+                "oneOf": [
                   {
+                    "type": "array",
+                    "maxItems": 0
+                  },
+                  {
+                    "type": "object",
+                    "description": "RSA証明書情報",
                     "$ref": "#/components/schemas/CertificateDetails"
                   }
                 ]
               },
               "ecdsa": {
-                "type": "object",
-                "description": "ECDSA証明書情報",
-                "allOf": [
+                "oneOf": [
                   {
+                    "type": "array",
+                    "maxItems": 0
+                  },
+                  {
+                    "type": "object",
+                    "description": "ECDSA証明書情報",
                     "$ref": "#/components/schemas/CertificateDetails"
                   }
                 ]
               }
             }
-          },
-          {
-            "anyOf": [
-              {
-                "type": "object",
-                "required": [
-                  "name",
-                  "rsa"
-                ]
-              },
-              {
-                "type": "object",
-                "required": [
-                  "name",
-                  "ecdsa"
-                ]
-              },
-              {
-                "type": "object",
-                "required": [
-                  "name",
-                  "rsa",
-                  "ecdsa"
-                ]
-              }
-            ]
           }
         ]
       },
@@ -3550,6 +3543,7 @@
           {
             "oneOf": [
               {
+                "type": "object",
                 "properties": {
                   "id": {
                     "type": "string",
@@ -3563,6 +3557,7 @@
                 ]
               },
               {
+                "type": "object",
                 "properties": {
                   "name": {
                     "$ref": "#/components/schemas/Name",
@@ -3605,46 +3600,22 @@
       },
       "RouteAuthorizationDetail": {
         "type": "object",
-        "oneOf": [
-          {
-            "type": "object",
-            "properties": {
-              "isACLEnabled": {
-                "type": "boolean",
-                "enum": [
-                  false
-                ],
-                "description": "認可設定を無効にする"
-              }
-            },
-            "required": [
-              "isACLEnabled"
-            ]
+        "properties": {
+          "isACLEnabled": {
+            "type": "boolean",
+            "description": "認可設定を有効にするかどうか"
           },
-          {
-            "type": "object",
-            "properties": {
-              "isACLEnabled": {
-                "type": "boolean",
-                "enum": [
-                  true
-                ],
-                "description": "認可設定を有効にする"
-              },
-              "groups": {
-                "type": "array",
-                "description": "認可するGroupのリスト",
-                "items": {
-                  "$ref": "#/components/schemas/RouteAuthorization"
-                },
-                "minItems": 1
-              }
+          "groups": {
+            "type": "array",
+            "description": "認可するGroupのリスト",
+            "items": {
+              "$ref": "#/components/schemas/RouteAuthorization"
             },
-            "required": [
-              "isACLEnabled",
-              "groups"
-            ]
+            "minItems": 1
           }
+        },
+        "required": [
+          "isACLEnabled"
         ]
       },
       "RouteAuthorizationDetailResponse": {
@@ -3652,9 +3623,6 @@
         "properties": {
           "isACLEnabled": {
             "type": "boolean",
-            "enum": [
-              true
-            ],
             "description": "認可設定が有効かどうか"
           },
           "groups": {
@@ -4268,6 +4236,7 @@
         ]
       },
       "SubscriptionList": {
+        "type": "object",
         "properties": {
           "subscriptions": {
             "type": "array",
```
