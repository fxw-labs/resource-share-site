# Code Wiki - 资源分享网站

> 本 Wiki 从源码层面梳理项目整体架构、模块职责、关键类型与函数、依赖关系及运行方式。
> 项目模块：`resource-share-site` | Go 1.25.3 | Gin + GORM

---

## 1. 项目概述

一个基于 Go 语言开发的资源分享平台，支持软件、电子资料、多媒体等资源的发布、检索、下载与交流。核心能力包括：

- 用户注册/登录与 JWT 认证
- 资源上传、审核、下载与积分消费
- 多级分类与树形分类管理
- 邀请码与邀请奖励体系
- 积分获取/消费/商城
- 文章博客与评论
- SEO/Sitemap/Meta 标签
- 管理员后台、IP 黑名单、广告位、访问日志

---

## 2. 技术栈

| 层级 | 技术 |
|------|------|
| 语言 | Go 1.25.3 |
| Web 框架 | [Gin](https://github.com/gin-gonic/gin) v1.11.0 |
| ORM | [GORM](https://gorm.io/) v1.25.12 |
| 数据库 | MySQL 8.0 / SQLite3 |
| 缓存 | Redis 7.0+（可选） |
| 认证 | JWT (`golang-jwt/jwt/v5`) |
| 密码 | bcrypt / SHA256（`utils` 中当前使用 SHA256） |
| 配置 | Viper (`spf13/viper`) |
| 部署 | Docker / Docker Compose / Makefile |

---

## 3. 项目结构

```
resource-share-site/
├── cmd/                    # 可执行程序入口
│   ├── server/            # 主 Web 服务器
│   ├── testauth/          # 认证模块测试
│   ├── testcategory/      # 分类模块测试
│   ├── testinvitation/    # 邀请模块测试
│   ├── testmiddleware/    # 中间件测试
│   ├── testpoints/        # 积分模块测试
│   ├── testresource/      # 资源模块测试
│   ├── testseo/           # SEO 模块测试
│   ├── testdb/            # 数据库测试
│   ├── testredis/         # Redis 测试
│   ├── testsessions/      # 会话测试
│   ├── testuserstatus/    # 用户状态测试
│   └── testconfig/        # 配置测试
├── config/                # YAML 配置文件
├── docs/                  # 项目文档（含本 Wiki）
├── internal/              # 内部包（项目核心代码）
│   ├── config/            # 配置加载、数据库/Redis 初始化
│   ├── database/          # 数据库迁移与默认数据
│   ├── handler/           # HTTP 处理器与路由注册
│   ├── middleware/        # Gin 中间件
│   ├── model/             # GORM 数据模型
│   └── service/           # 业务逻辑服务
├── pkg/                   # 可被外部复用的公共包
│   ├── errors/            # 应用错误码
│   └── utils/             # JWT、密码、邀请码、时间、分页等工具
├── web/                   # 前端资源
│   ├── static/            # CSS/JS
│   └── templates/         # Go HTML 模板
├── Dockerfile             # 多阶段构建镜像
├── docker-compose.yml     # 本地完整编排
├── Makefile               # 常用构建/测试/部署命令
└── go.mod / go.sum        # Go 模块依赖
```

---

## 4. 架构设计

采用经典的分层架构，职责如下：

```
┌─────────────────────────────────────────────┐
│  Web Layer                                  │
│  - web/templates (HTML 页面)                │
│  - internal/handler (HTTP 处理器/路由)       │
├─────────────────────────────────────────────┤
│  Middleware Layer                           │
│  - internal/middleware (CORS/认证/限流/日志) │
├─────────────────────────────────────────────┤
│  Service Layer                              │
│  - internal/service/* (业务逻辑)             │
├─────────────────────────────────────────────┤
│  Model / Data Layer                         │
│  - internal/model (GORM 模型)                │
│  - internal/config (DB/Redis 连接)           │
│  - internal/database (迁移/种子数据)          │
└─────────────────────────────────────────────┘
```

- **低耦合**：Handler 通过 `NewXxxService(db)` 构造函数注入服务，不直接依赖具体实现细节。
- **可测试性**：服务层主要依赖 `*gorm.DB`，便于单元测试替换数据库连接。
- **统一错误**：`pkg/errors` 定义业务错误码，服务层与 Handler 均可使用。

---

## 5. 入口与启动流程

主入口文件：[cmd/server/main.go](file:///workspace/cmd/server/main.go)

启动步骤：

1. **初始化数据库**：调用 `config.InitDatabase()`，当前硬编码使用 SQLite（`resource_share.db`）。
2. **自动迁移**：`migrateDatabase()` 调用 `db.AutoMigrate(...)` 创建/更新所有表。
3. **初始化 Gin**：`gin.Default()`，默认已含 Logger 与 Recovery。
4. **注册全局中间件**：`middleware.RegisterMiddlewares(router)`。
5. **创建 Handler**：`handler.NewHandler(db)`，同时实例化所有 Service。
6. **注册业务路由**：`h.RegisterRoutes(router)`。
7. **设置静态路由**：`setupRoutes(router)` 注册 `/static`、`/uploads` 及错误处理。
8. **启动服务**：读取 `PORT` 环境变量，默认 `8080`。

> 注意：当前主入口未使用 `config.LoadConfig()`，而是直接构造 `DatabaseConfig`；配置文件体系由测试程序与潜在扩展使用。

---

## 6. 配置体系

配置文件位置：[config/config.yaml](file:///workspace/config/config.yaml)

### 6.1 配置结构

配置由 [internal/config/config.go](file:///workspace/internal/config/config.go) 中的 `AppConfig` 统一管理：

| 结构体 | 说明 |
|--------|------|
| `AppConfig` | 根配置，包含 Database/Redis/App/Log |
| `DatabaseConfig` | 类型、主机、端口、库名、用户、密码、字符集 |
| `RedisConfig` | 主机、端口、密码、DB |
| `AppSettings` | 应用名、版本、环境、Host、Port、SecretKey、超时、请求体大小 |
| `LogConfig` | 日志级别、格式、输出方式、文件滚动策略 |

### 6.2 加载方式

- `LoadConfig(path)`：从 YAML 文件加载，支持环境变量覆盖（前缀 `RSS_`）。
- `LoadConfigFromEnv()`：纯环境变量加载。
- `LoadConfigFromFileOrEnv(path)`：文件或环境变量组合加载。

### 6.3 默认值

- 数据库类型：`sqlite`
- 端口：`8080`
- SecretKey：`your-secret-key-change-in-production`（生产环境必须修改）
- 日志级别：`info`

### 6.4 数据库初始化

[internal/config/database.go](file:///workspace/internal/config/database.go)

- `InitDatabase(cfg)` 根据 `Type` 选择 MySQL 或 SQLite Dialector。
- 自动调用 `AutoMigrate()` 迁移模型。
- GORM Logger 默认开启 `Info` 级别。

### 6.5 Redis 初始化

[internal/config/redis.go](file:///workspace/internal/config/redis.go)

- `InitRedisClient(cfg)` 创建 `go-redis/v8` 客户端并 Ping 验证。
- 提供 `RedisCache` 接口与 `RedisClient` 包装器，覆盖 String/Hash/List/ZSet/流水线等常用操作。
- 提供 `RedisKeyBuilder` 用于构造带前缀的键名。

---

## 7. 数据模型与关系

所有模型位于 [internal/model/](file:///workspace/internal/model/)。

### 7.1 模型清单

| 文件 | 模型 | 表名 | 核心职责 |
|------|------|------|----------|
| `user.go` | `User` | `users` | 用户基本信息、角色、状态、积分、邀请关系 |
| `category.go` | `Category` | `categories` | 多级分类树 |
| `resource.go` | `Resource` | `resources` | 影视资源元数据、豆瓣/IMDB/TMDB 信息、审核状态 |
| `resource_link.go` | `ResourceLink` | `resource_links` | 影视资源下载链接（磁力/电驴/网盘等） |
| `comment.go` | `Comment` | `comments` | 资源评论与嵌套回复 |
| `article.go` | `Article` / `ArticleComment` | `articles` / `article_comments` | 文章博客与文章评论 |
| `invitation.go` | `Invitation` | `invitations` | 邀请码与邀请记录 |
| `points_rule.go` | `PointsRule` | `points_rules` | 积分规则定义 |
| `point_record.go` | `PointRecord` | `point_records` | 积分流水 |
| `mall.go` | `Product` / `MallOrder` | `products` / `mall_orders` | 积分商城商品与订单 |
| `seo.go` | `SEOConfig` / `MetaTag` / `SitemapUrl` / `SEOKeyword` / `SEORank` / `SEOReport` / `SEOEvent` | `seo_configs` 等 | SEO 全链路数据 |
| `ad.go` | `Ad` | `ads` | 广告位管理 |
| `visit_log.go` | `VisitLog` | `visit_logs` | 访问日志与埋点 |
| `ip_blacklist.go` | `IPBlacklist` | `ip_blacklists` | IP 黑名单 |
| `other.go` | `Permission` / `Session` / `AdminLog` / `ImportTask` | `permissions` 等 | 权限、会话、审计日志、导入任务 |

### 7.2 核心枚举

```go
// ResourceStatus
pending / approved / rejected

// ResourceSource
manual / user / crawler / excel

// MediaType（影视资源类型）
movie / tv / anime / documentary / concert

// LinkType（下载链接类型）
magnet / ed2k / thunder / baidu / aliyun / quark / xunlei / 115 / other

// LinkSource（链接来源）
user / crawler / admin

// LinkStatus（链接状态）
active / dead / reported / banned

// CommentStatus
pending / approved / rejected

// ArticleStatus
draft / pending / published / archived

// InvitationStatus
pending / completed / expired

// ProductStatus
active / inactive / out_of_stock

// ProductCategory
vip / resource / service / gift

// OrderStatus
pending / paid / completed / cancelled / refunded

// PointType
income / expense

// PointSource
invite_reward / resource_download / admin_add / daily_checkin / upload_reward

// SEOConfigType
home / list / detail / category / resource
```

### 7.3 实体关系（文字版 ERD）

```
User
├── 1:N Resource          (UploadedByID)
├── 1:N Comment           (UserID)
├── 1:N Article           (AuthorID)
├── 1:N ArticleComment    (UserID)
├── 1:N PointRecord       (UserID)
├── 1:N MallOrder         (UserID)
├── 1:N Invitation        (InviterID / InviteeID)
├── 1:N VisitLog          (UserID)
├── 1:N Session           (UserID)
├── 1:N AdminLog          (AdminID)
├── 1:N IPBlacklist       (BannedByID)
├── 1:N SEOEvent          (UserID)
└── 自引用 1:N            (InvitedByID)

Category
├── 自引用 1:N            (ParentID，树形)
└── 1:N Resource          (CategoryID)

Resource
├── N:1 Category
├── N:1 User（上传者）
├── N:1 User（审核者）
├── 1:N ResourceLink      (MovieID)
└── 1:N Comment           (ResourceID)

ResourceLink
├── N:1 Resource          (MovieID)
└── 可按 douban_id / imdb_id / tmdb_id 查询

Comment / ArticleComment
├── N:1 User
├── N:1 Resource / Article
└── 自引用 1:N            (ParentID，嵌套回复)

Product
└── 1:N MallOrder         (ProductID)

SEOKeyword
└── 1:N SEORank           (KeywordID)
```

---

## 8. 业务服务层

所有服务位于 [internal/service/](file:///workspace/internal/service/)。

### 8.1 `auth` - 认证服务

文件：[internal/service/auth/auth.go](file:///workspace/internal/service/auth/auth.go)

| 类型/函数 | 说明 |
|-----------|------|
| `AuthService` | 接口：Login/Register/ChangePassword/UpdateProfile/FindUserByIdentifier/VerifyPassword/HashPassword |
| `AuthServiceImpl` | 实现，依赖 `*gorm.DB` |
| `GORMContext` | 携带 `*gorm.DB` 的上下文 |
| `LoginRequest` / `RegisterRequest` / `ChangePasswordRequest` / `UpdateProfileRequest` | 请求结构体 |
| `Login()` | 支持用户名/邮箱登录，生成 JWT |
| `Register()` | 校验唯一性，处理邀请码与积分奖励 |
| `HashPassword()` / `VerifyPassword()` | bcrypt 加密与校验 |

文件：[internal/service/auth/permission_service.go](file:///workspace/internal/service/auth/permission_service.go)

- `IsAdmin(userID)` / `RequireAdmin(userID)`
- `IsOwnerOrAdmin(userID, ownerID)` / `RequireOwnerOrAdmin(...)`

### 8.2 `user` - 用户状态管理

文件：[internal/service/user/user_status.go](file:///workspace/internal/service/user/user_status.go)

| 函数 | 说明 |
|------|------|
| `GetUserStatus` | 获取用户状态视图 |
| `BanUser` / `UnbanUser` | 封禁/解封 |
| `ActivateUser` / `DeactivateUser` | 激活/禁用 |
| `BatchBanUsers` / `BatchUnbanUsers` | 批量操作 |
| `IsUserActive` | 检查用户是否活跃 |
| `GetBannedUsers` | 获取封禁列表 |
| `GetUserStatusHistory` | 状态变更历史 |

### 8.3 `category` - 分类体系

文件：[internal/service/category/category_service.go](file:///workspace/internal/service/category/category_service.go)

| 函数 | 说明 |
|------|------|
| `CreateCategory` / `UpdateCategory` / `DeleteCategory` | 分类 CRUD |
| `GetCategoryTree` | 递归预加载分类树 |
| `GetCategoryPath` | 自底向上路径 |
| `MoveCategory` | 移动分类，防止循环 |
| `GetRootCategories` / `GetChildCategories` | 层级查询 |

文件：[internal/service/category/permission_service.go](file:///workspace/internal/service/category/permission_service.go)

- `CategoryPermission` / `PermissionService`
- 支持直接权限、继承权限、全局权限、批量授权/撤销

文件：[internal/service/category/statistics_service.go](file:///workspace/internal/service/category/statistics_service.go)

- 分类统计、排行、趋势

### 8.4 `resource` - 资源管理

文件：[internal/service/resource/resource_service.go](file:///workspace/internal/service/resource/resource_service.go)

| 函数 | 说明 |
|------|------|
| `CreateResource` | 创建资源，默认状态 `pending` |
| `UpdateResource` | 仅允许修改未审核通过资源 |
| `DeleteResource` | 软/硬删除 |
| `GetResources` / `SearchResources` | 列表与搜索 |
| `DownloadResource` | 下载并扣除积分 |
| `ViewResource` | 浏览量 +1 |
| `GetPopularResources` / `GetFreeResources` | 热门/免费资源 |

文件：[internal/service/resource/review_service.go](file:///workspace/internal/service/resource/review_service.go)

- `ReviewResource` / `BatchReviewResources`：审核资源
- `GetPendingResources` / `GetReviewedResources`
- `AutoApproveResource`：自动审核

文件：[internal/service/resource/category_management_service.go](file:///workspace/internal/service/resource/category_management_service.go)

- `MoveResourceToCategory` / `BatchMoveResources`
- `GetCategoryResourceStats` / `FindSimilarResources`

文件：[internal/service/resource/statistics_service.go](file:///workspace/internal/service/resource/statistics_service.go)

- 资源统计、上传者排行、趋势分析

### 8.5 `invitation` - 邀请系统

文件：[internal/service/invitation/invitation_service.go](file:///workspace/internal/service/invitation/invitation_service.go)

| 函数 | 说明 |
|------|------|
| `GenerateInviteCode` | 生成邀请码，默认 30 天有效 |
| `ValidateInviteCode` | 校验邀请码 |
| `CompleteInvitation` | 完成邀请并发放积分 |
| `GetInvitationsByInviter` | 邀请人维度的邀请列表 |

文件：[internal/service/invitation/relationship_service.go](file:///workspace/internal/service/invitation/relationship_service.go)

- 邀请树、邀请路径、层级统计

文件：[internal/service/invitation/reward_service.go](file:///workspace/internal/service/invitation/reward_service.go)

- 邀请奖励规则、多级奖励计算与发放

文件：[internal/service/invitation/leaderboard_service.go](file:///workspace/internal/service/invitation/leaderboard_service.go)

- 邀请排行榜

### 8.6 `points` - 积分系统

文件：[internal/service/points/earning_service.go](file:///workspace/internal/service/points/earning_service.go)

| 函数 | 说明 |
|------|------|
| `EarnPointsByInvite` | 邀请奖励积分 |
| `EarnPointsByResourceUpload` | 上传奖励 |
| `EarnPointsByResourceDownload` | 下载奖励 |
| `EarnPointsByDailyCheckin` | 每日签到 |
| `EarnPointsByAdmin` | 管理员赠送 |

文件：[internal/service/points/consumption_service.go](file:///workspace/internal/service/points/consumption_service.go)

- `SpendPointsForPurchase` / `SpendPointsForDownload` / `SpendPointsForVipUpgrade`
- `RefundPoints`：积分退款

文件：[internal/service/points/mall_service.go](file:///workspace/internal/service/points/mall_service.go)

- 商品 CRUD、订单创建、购买、取消、退款

文件：[internal/service/points/statistics_service.go](file:///workspace/internal/service/points/statistics_service.go)

- 用户积分汇总、趋势、排行、系统积分统计

### 8.7 `article` - 文章博客

文件：[internal/service/article/article_service.go](file:///workspace/internal/service/article/article_service.go)

| 函数 | 说明 |
|------|------|
| `CreateArticle` | 创建文章，自动生成 slug |
| `GetArticleByID` / `GetArticleBySlug` | 按 ID 或 slug 查询 |
| `UpdateArticle` / `DeleteArticle` | 更新/软删除 |
| `PublishArticle` / `UnpublishArticle` | 发布/下架 |
| `IncrementViewCount` / `IncrementLikeCount` | 计数器 |
| `GetCategories` / `GetPopularTags` | 分类与标签 |

文件：[internal/service/article/article_comment_service.go](file:///workspace/internal/service/article/article_comment_service.go)

- 文章评论 CRUD、审核、点赞

### 8.8 `seo` - SEO 服务

文件：[internal/service/seo/config_service.go](file:///workspace/internal/service/seo/config_service.go)

- SEO 配置 CRUD、Meta 标签生成、Sitemap 生成

文件：[internal/service/seo/middleware.go](file:///workspace/internal/service/seo/middleware.go)

- `SEOMiddleware()`：根据请求路径自动注入 SEO 上下文
- `GenerateSEOResponse()` / `RenderMetaTags()` / `GenerateJSONLD()`

文件：[internal/service/seo/management_service.go](file:///workspace/internal/service/seo/management_service.go)

- 关键词、排名追踪、SEO 报告、SEO 事件

### 8.9 `session` - 会话管理

文件：[internal/service/session/session.go](file:///workspace/internal/service/session/session.go)

- `SessionService` 接口：创建/获取/更新/刷新/删除会话
- `SessionServiceImpl`：优先 Redis，回退数据库
- `CleanExpiredSessions`：清理过期会话

---

## 9. HTTP 处理器与路由

核心文件：[internal/handler/handler.go](file:///workspace/internal/handler/handler.go)

### 9.1 Handler 结构

```go
type Handler struct {
    db                    *gorm.DB
    authService           *auth.AuthServiceImpl
    categoryService       *category.CategoryService
    resourceService       *resource.ResourceService
    invitationService     *invitation.InvitationService
    mallService           *points.MallService
    seoService            *seo.ManagementService
    articleService        *article.ArticleService
    articleCommentService *article.ArticleCommentService
}
```

所有服务在 `NewHandler(db)` 中一次性构造完成。

### 9.2 路由总览

| 分组 | 方法 | 路径 | Handler | 说明 |
|------|------|------|---------|------|
| - | GET | `/` | `HomePage` | 首页 |
| - | GET | `/health` | `HealthCheck` | 健康检查 |
| 页面 | GET | `/resources` | `ResourcesPage` | 资源列表页 |
| 页面 | GET | `/categories` | `CategoriesPage` | 分类页 |
| 页面 | GET | `/search` | `SearchPage` | 搜索页 |
| 页面 | GET | `/resource/:id` | `ResourceDetailPage` | 资源详情页 |
| 页面 | GET | `/login` | `LoginPage` | 登录页 |
| 页面 | GET | `/register` | `RegisterPage` | 注册页 |
| 页面 | GET | `/articles` | `ArticlesPage` | 文章列表页 |
| 页面 | GET | `/article/:slug` | `ArticleDetailPage` | 文章详情页 |
| Auth | POST | `/auth/register` | `Register` | 注册 |
| Auth | POST | `/auth/login` | `Login` | 登录 |
| Auth | POST | `/auth/logout` | `Logout` | 登出 |
| Auth | GET | `/auth/me` | `GetCurrentUser` | 当前用户 |
| 用户 | GET | `/users/` | `ListUsers` | 用户列表 |
| 用户 | GET | `/users/:id` | `GetUser` | 用户详情 |
| 分类 | GET | `/categories/` | `ListCategories` | 分类列表 |
| 分类 | POST | `/categories/` | `CreateCategory` | 创建分类 |
| 分类 | GET | `/categories/:id` | `GetCategory` | 分类详情 |
| 资源 | GET | `/resources/` | `ListResources` | 资源列表 |
| 资源 | POST | `/resources/` | `CreateResource` | 创建资源 |
| 资源 | GET | `/resources/:id` | `GetResource` | 资源详情 |
| 评论 | GET | `/comments/` | `ListComments` | 评论列表 |
| 评论 | POST | `/comments/` | `CreateComment` | 创建评论 |
| 评论 | GET | `/comments/:id` | `GetComment` | 评论详情 |
| 评论 | DELETE | `/comments/:id` | `DeleteComment` | 删除评论 |
| 文章 | GET | `/articles/` | `ListArticles` | 文章列表 |
| 文章 | GET | `/articles/:id` | `GetArticle` | 文章详情 |
| 文章 | GET | `/articles/categories/list` | `GetArticleCategories` | 文章分类 |
| 文章 | GET | `/articles/tags/popular` | `GetPopularTags` | 热门标签 |
| 文章 | GET | `/articles/:id/comments` | `ListArticleComments` | 文章评论列表 |
| 文章 | POST | `/articles/:id/comments` | `CreateArticleComment` | 创建文章评论 |
| API 评论 | POST | `/api/comments/` | `CreateCommentAPI` | API 创建评论 |
| API 评论 | POST | `/api/comments/:id/like` | `LikeCommentAPI` | 点赞评论 |
| API 文章 | POST | `/api/articles/:id/like` | `LikeArticleAPI` | 点赞文章 |
| 管理后台 | GET | `/admin/` | `AdminPage` | 后台首页（需认证） |
| 管理后台 | POST | `/admin/articles` | `CreateArticle` | 创建文章（需认证） |
| 管理后台 | POST | `/admin/articles/:id/like` | `LikeArticle` | 点赞文章（需认证） |
| 邀请 | POST | `/invitations/` | `CreateInvitation` | 创建邀请 |
| 邀请 | GET | `/invitations/` | `GetInvitations` | 邀请列表 |
| 积分 | GET | `/points/balance` | `GetPointsBalance` | 积分余额 |
| 积分 | POST | `/points/checkin` | `DailyCheckin` | 每日签到 |
| 积分 | GET | `/points/records` | `GetPointsRecords` | 积分记录 |
| 商城 | GET | `/mall/products` | `ListProducts` | 商品列表 |
| 商城 | POST | `/mall/purchase` | `PurchaseProduct` | 购买商品 |
| SEO | GET | `/seo/sitemap.xml` | `GenerateSitemap` | Sitemap |
| SEO | GET | `/seo/keywords` | `ListKeywords` | 关键词列表 |
| 统计 | GET | `/stats/system` | `GetSystemStatistics` | 系统统计 |

### 9.3 认证方式

- Handler 内使用 `getCurrentUserID(c)` 从 `Authorization: Bearer <token>` 解析 JWT。
- `/admin` 路由组挂载了 `AuthRequired` 中间件。
- 其他需要认证的接口（如创建资源、创建评论）大多在 Handler 内部自行调用 `getCurrentUserID`。

---

## 10. 中间件

核心文件：[internal/middleware/middleware.go](file:///workspace/internal/middleware/middleware.go) 与 [internal/middleware/auth.go](file:///workspace/internal/middleware/auth.go)

### 10.1 全局中间件（RegisterMiddlewares）

| 中间件 | 说明 |
|--------|------|
| `CORS()` | 跨域支持 |
| `RequestLogger()` | Gin 默认请求日志 |
| `Recovery()` | Panic 恢复 |
| `RateLimit(...)` | 限流（当前未启用） |
| `CacheMiddleware()` | 缓存（当前未启用） |

### 10.2 认证与权限中间件

| 中间件 | 说明 |
|--------|------|
| `AuthMiddleware()` | JWT 强制认证 |
| `OptionalAuthMiddleware()` | 可选认证 |
| `AdminMiddleware()` | 强制管理员角色 |
| `RequireUploadMiddleware()` | 强制上传权限 |
| `ActiveUserMiddleware(...)` | 检查用户状态是否活跃 |
| `OwnerOrAdminMiddleware(...)` | 资源所有者或管理员 |
| `RateLimitMiddleware(limit, window)` | 内存版 IP 限流 |
| `RequestIDMiddleware()` | 请求 ID |

### 10.3 AuthUser 上下文

```go
type AuthUser struct {
    ID            uint
    Username      string
    Email         string
    Role          string
    Status        string
    CanUpload     bool
    PointsBalance int
    InviteCode    string
}
```

通过 `AuthUserKey` 存入 Gin Context，可由 `AuthUserFromContext(c)` 取出。

---

## 11. 工具包

### 11.1 `pkg/utils/helpers.go`

| 函数/类型 | 说明 |
|-----------|------|
| `JWTClaims` | JWT 声明结构体 |
| `GenerateToken(userID, username)` | 生成 24 小时有效 JWT |
| `ParseToken(tokenString)` | 解析 JWT |
| `GenerateInviteCode()` | UUID 邀请码 |
| `HashPassword(password)` | SHA256 密码哈希 |
| `VerifyPassword(password, hash)` | 密码校验 |
| `GenerateRandomString(n)` | 加密安全随机字符串 |
| `GetCurrentDate()` / `GetCurrentMonth()` / `GetCurrentQuarter()` | 时间格式化 |
| `GetStartOfDay` / `GetEndOfDay` 等 | 日期范围计算 |
| `Paginate` | 分页参数结构体，含 `GetOffset()` / `GetLimit()` |

### 11.2 `pkg/errors/errors.go`

- `AppError`：带 Code 与 Message 的应用错误。
- 错误码段：通用 `1000-1999`、用户 `2000-2999`、资源 `3000-3999`、积分 `4000-4999`、权限 `5000-5999`。

---

## 12. 数据库迁移与默认数据

文件：[internal/database/migration.go](file:///workspace/internal/database/migration.go)

- `RunMigrations(db)`：执行 GORM AutoMigrate。
- `CreateDefaultData(db)`：创建默认管理员、积分规则、权限、分类。
- `RollbackMigrations(db)`：删除所有表（危险操作）。
- `GetMigrationStatus(db)`：查看表列表与统计。

默认管理员账号：`admin` / `admin123`（生产环境务必修改）。

---

## 13. 测试程序

`cmd/` 下包含多个独立测试程序，用于验证各模块：

| 程序 | 用途 |
|------|------|
| `testauth` | 认证服务测试 |
| `testcategory` | 分类服务测试 |
| `testinvitation` | 邀请服务测试 |
| `testmiddleware` | 中间件测试 |
| `testpoints` | 积分服务测试 |
| `testresource` | 资源服务测试 |
| `testseo` | SEO 服务测试 |
| `testdb` | 数据库连接与迁移测试 |
| `testredis` | Redis 连接测试 |
| `testsessions` | 会话服务测试 |
| `testuserstatus` | 用户状态服务测试 |
| `testconfig` | 配置加载测试 |

---

## 14. 构建与运行

### 14.1 依赖安装

```bash
go mod download
```

### 14.2 本地运行

```bash
# 开发模式
make dev

# 生产模式
make run

# 手动编译运行
go build -o build/main cmd/server/main.go
./build/main
```

### 14.3 Docker 部署

```bash
# 启动全部服务（含 MySQL、Redis、Adminer）
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止
docker-compose down
```

### 14.4 常用 Makefile 命令

| 命令 | 说明 |
|------|------|
| `make build` | 编译应用 |
| `make test` | 运行测试 |
| `make test-coverage` | 生成覆盖率报告 |
| `make fmt` | 格式化代码 |
| `make lint` | 代码检查 |
| `make docker-up` | Docker 启动 |
| `make docker-down` | Docker 停止 |
| `make migrate` | 数据库迁移 |
| `make clean` | 清理构建产物 |

---

## 15. 依赖关系图

```
cmd/server/main.go
    ├── internal/config        (数据库/Redis/配置加载)
    ├── internal/database      (迁移与默认数据，可选)
    ├── internal/handler       (HTTP 层)
    │     ├── internal/service/*  (业务服务)
    │     └── pkg/utils           (JWT/分页/时间)
    ├── internal/middleware    (全局中间件)
    └── internal/model         (数据模型)

internal/service/*
    ├── internal/model
    ├── internal/service/auth  (部分服务依赖 GORMContext)
    └── pkg/utils

pkg/utils
    └── 第三方库 (jwt, uuid)
```

---

## 16. 注意事项

- 当前主程序 [cmd/server/main.go](file:///workspace/cmd/server/main.go) 直接硬编码使用 SQLite，未读取 `config.yaml`；如需接入 MySQL 或 Redis，需扩展启动逻辑。
- `utils/helpers.go` 中密码使用 SHA256 哈希；`auth.go` 实现使用 bcrypt，二者存在不一致，后续应统一为 bcrypt。
- JWT SecretKey 当前为硬编码 `your-secret-key`，生产环境必须替换为随机密钥并通过配置文件或环境变量注入。
- `/admin` 路由组仅挂载了 `AuthRequired`，未挂载 `AdminRequired`；部分管理接口的权限校验需补全。
- 限流中间件 `RateLimitMiddleware` 使用内存存储，分布式部署时应切换为 Redis。
- SEO 中间件与配置服务已完整实现，但需要在 HTML 模板中读取 `gin.Context` 里的 SEO 数据并渲染。