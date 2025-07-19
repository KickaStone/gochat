## UserInfo

|  **Attr**  | **type** | **size** |   **label**    |            **comment**            |
| :--------: | :------: | :------: | :------------: | :-------------------------------: |
|     id     |  int64   |          |   primaryKey   |        auto increament id         |
|    uuid    |   char   |    20    |  uniqueIndex   |          user unique id           |
|  nickname  | varchar  |    20    |                |             nickname              |
| telephone  |   char   |    11    |     index      |       telephone 1xxxxxxxxxx       |
|   email    |   char   |    30    |                |               email               |
|   avatar   |   char   |   255    |    not null    |              avatar               |
|   gender   |   int8   |          |                |      gender, 0:male,1:female      |
| signature  | varchar  |   100    |                |        Personal signature         |
|  password  |   char   |    18    |                |             password              |
|  birthday  |   char   |    8     |                |         birthday yyyymmdd         |
| created_at | datetime |          | index not null |           created time            |
| deleted_at | datetime |          |                |           deleted time            |
|  is_admin  |   int8   |          |    not null    |    user is admin, 0:not, 1:is     |
|   status   |   int8   |          |    not null    | user status, 0:nomarl, 1:disabled |

## GroupInfo

