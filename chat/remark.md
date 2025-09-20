### 3.1 分库分表思路
	1.分库：按 user_id 范围 或 hash(user_id) 拆分库。
        •例如：user_id % 1024 = 库号，可扩展到 1024 库。
        •每库承载 1000 万用户 → 1000 万 × 150 好友 = 15 亿关系对。
	2.分表：库内再拆表，避免单表过大。
        •例如：user_id % 1024 = 表号，每库 1024 表。
        •单表 ~10 万 ~50 万用户，关系数 1500 万以内，可接受。
        
### 3.2 表结构设计（好友关系）

```mysql

CREATE TABLE friend_relation (
    user_id     BIGINT NOT NULL,   -- 用户A
    friend_id   BIGINT NOT NULL,   -- 用户B
    relation    TINYINT NOT NULL,  -- 关系类型 (好友=1, 黑名单=2, 关注=3)
    create_time DATETIME NOT NULL,
    PRIMARY KEY (user_id, friend_id),
    INDEX idx_friend (friend_id, user_id) -- 用于共同好友/反查
) ENGINE=InnoDB;

```

### 3.3 获取用户id对应的库和表
```textmate
    // user_id 对应到唯一一张表，关系查询时只需定位一次，避免跨库 JOIN。
    func getShard(userID int64) (dbIndex, tableIndex int64) {
        dbIndex := (userID >> 10) % 1024       // 先做右移降低热点
        tableIndex := userID % 1024
        return dbIndex, tableIndex
    }

```

### 3.4 相关用户操作
#### 1:加好友
friend_relation 写入两条数据

#### 2:加好友黑名单
```mysql
select * from friend_relation where user_id = 100 and  friend_id = 101
```
上边的好友 relation设置成3

#### 3:查好友列表
```mysql
select * from friend_relation where user_id = 100 AND relation = 1
```
缓存好友列表 redis
SADD friends:1001 1002 1003 1004
SADD friends:2001 1003 1005 1006

#### 4:查黑名单
```mysql
select * from friend_relation where user_id = 100 and relation = 2
```

#### 5:查是否被对方拉黑
```mysql
select * from friend_relation where user_id = 100 AND friend_id = 1001 AND relation = 2
```

#### 6:查询共同的好友
```mysql
select * from friend_relation where user_id = 100 AND relation = 1;
select * from friend_relation where user_id = 101 AND relation = 1;
```
取交集就是共同的好友

### 3.5 微博关注和粉丝

```mysql
### 关注表
CREATE TABLE follow_relation1 (
    user_id   BIGINT NOT NULL, -- 谁
    follow_id BIGINT NOT NULL, -- 关注了谁
    create_time DATETIME NOT NULL,
    PRIMARY KEY (user_id, follow_id)
);

### 粉丝表
CREATE TABLE follow_relation2 (
     follow_id BIGINT NOT NULL, -- 关注了谁
     user_id   BIGINT NOT NULL, -- 谁
     create_time DATETIME NOT NULL,
     PRIMARY KEY (follow_id, user_id)
);

```