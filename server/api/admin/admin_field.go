// +----------------------------------------------------------------------
// | Kumo Admin [ 管理系统 ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 大连星韵网络科技有限公司 All rights reserved.
// +----------------------------------------------------------------------
// | Licensed ( https://opensource.org/licenses/MIT )
// +----------------------------------------------------------------------
// | Author: 喜羊羊 <751300685@qq.com>
// +----------------------------------------------------------------------

package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

// ===================== 资源列表 =====================

type ResourceListReq struct {
	g.Meta `path:"/admin/field/resourceList" method:"get" tags:"AdminField" summary:"获取所有资源列表"`
}

type ResourceListRes struct {
	*adminin.ResourceListModel
}
