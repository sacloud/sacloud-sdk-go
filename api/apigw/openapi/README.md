APIゲートウェイのOpenAPI定義は以下のページで公開されています。

https://manual.sakura.ad.jp/api/cloud/apigw/

APIゲートウェイのOpenAPI定義は単体としては正しく記述されていると認識しておりますが、我々の側で `ogen` の制約により一部の機能が正しく生成されないため、必要に応じて定義を加工して利用しています。

- `"properties": null` で `ogen` が混乱するためこの記述は削除
- `"writeOnly": true` に `ogen` が対応していないため、必要に応じて削除
- discriminatorのない `oneOf` においては `ogen` のサポートが弱く、状況に応じて置換
- 逆に空配列を返しうる箇所には `oneOf` を明示的に追補
- プロパティや配列要素の型はOpenAPIとしては必須ではないのですが、 `ogen` では省略してしまうと `jx.Raw` 型にマッピングされてしまい取り扱いが困難なので、必要に応じて `"type":` を追補

```patch
diff --git a/api/apigw/openapi/openapi.json b/api/apigw/openapi/openapi.json
index d060b048..6fa7c4dc 100644
--- a/api/apigw/openapi/openapi.json
+++ b/api/apigw/openapi/openapi.json
@@ -1,7 +1,7 @@
 {
   "openapi": "3.0.3",
   "info": {
-    "version": "2.2.0",
+    "version": "2.2.0+patched@sdk",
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
@@ -1888,6 +1900,7 @@
                   ],
                   "properties": {
                     "apigw": {
+                      "type": "object",
                       "properties": {
                         "plans": {
                           "type": "array",
@@ -2163,11 +2176,13 @@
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
@@ -2216,11 +2231,13 @@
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
@@ -2880,8 +2897,6 @@
               "bucketName",
               "endpoint",
               "region",
-              "accessKeyID",
-              "secretAccessKey",
               "useDocumentIndex"
             ]
           }
@@ -3142,8 +3157,7 @@
           },
           {
             "required": [
-              "userName",
-              "password"
+              "userName"
             ]
           }
         ]
@@ -3188,7 +3202,6 @@
           {
             "required": [
               "key",
-              "secret",
               "algorithm"
             ]
           }
@@ -3220,8 +3233,7 @@
           },
           {
             "required": [
-              "userName",
-              "secret"
+              "userName"
             ]
           }
         ]
@@ -3380,50 +3392,32 @@
                 ]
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
@@ -3605,6 +3599,7 @@
           {
             "oneOf": [
               {
+                "type": "object",
                 "properties": {
                   "id": {
                     "type": "string",
@@ -3618,6 +3613,7 @@
                 ]
               },
               {
+                "type": "object",
                 "properties": {
                   "name": {
                     "example": "groupName",
@@ -3668,46 +3664,22 @@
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
@@ -3715,9 +3687,6 @@
         "properties": {
           "isACLEnabled": {
             "type": "boolean",
-            "enum": [
-              true
-            ],
             "description": "認可設定が有効かどうか"
           },
           "groups": {
@@ -4383,6 +4352,7 @@
         ]
       },
       "SubscriptionList": {
+        "type": "object",
         "properties": {
           "subscriptions": {
             "type": "array",
```
