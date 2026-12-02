---
title: Enums
weight: 10
---

Use string constants for permission names. A named string type can group permissions and catch mistakes in your own application APIs.

```go
type Ability string
const EditArticles Ability = "edit articles"
allowed, err := user.Can(ctx, permission.Name(string(EditArticles)))
```

`Name` always means a name, even when it contains only digits. `ID` always means a primary key. This explicit distinction replaces PHP's mixed enum, string, integer and model argument conversion.
