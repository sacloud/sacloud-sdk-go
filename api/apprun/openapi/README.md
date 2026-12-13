AppRun共用型のOpenAPI定義は以下のページで公開されています。

https://manual.sakura.ad.jp/api/cloud/portal/?api=apprun-shared-api

現在はv1.5.0を利用しています。api/apprunではいくつかの変更をOpenAPIや生成したコードに施しています。

- OpenAPIにtypeが足りない
- exampleをうまく処理できない

```patch
diff --git a/api/apprun/openapi/openapi.yaml b/api/apprun/openapi/openapi.yaml
index e75eb20d..2a1b7645 100644
--- a/api/apprun/openapi/openapi.yaml
+++ b/api/apprun/openapi/openapi.yaml
@@ -1,6 +1,6 @@
 openapi: 3.0.0
 info:
-  version: 1.5.0
+  version: "1.5.0+patched@sdk"
   title: AppRun共用型 APIドキュメント
   contact:
     name: SAKURA internet Inc.
@@ -1882,7 +1882,6 @@ components:
         meta:
           type: object
           nullable: true
-          example: null
         data:
           type: array
           items:
@@ -1912,7 +1911,6 @@ components:
         meta:
           type: object
           nullable: true
-          example: null
         data:
           type: array
           items:
@@ -1947,6 +1947,7 @@ components:
           type: array
           maxItems: 10
           items:
+            type: object
             required:
               - from_ip
               - from_ip_prefix_length
@@ -1975,6 +1976,7 @@ components:
           type: array
           maxItems: 10
           items:
+            type: object
             required:
               - from_ip
               - from_ip_prefix_length
@@ -2438,6 +2440,7 @@ components:
           type: array
           maxItems: 10
           items:
+            type: object
             required:
               - from_ip
               - from_ip_prefix_length
```
