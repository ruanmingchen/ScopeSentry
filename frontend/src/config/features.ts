// 架构改造 P0-F4/F5:功能冻结开关。
//
// 原则:冻结 = 隐藏 UI / 关闭出站, **不删除后端能力与数据**。
//   - 后端 LoadPlugin、server_plugin 调度、plugins(type=server)/variable 数据保持不变;
//   - 需要重新启用时改为 true 即可(可回滚)。
export const features = {
  // F4:服务端插件(Yaegi)编辑 / 市场导入 UI。默认冻结。
  serverPluginUI: false,
  // F5:远程云外连(在线插件市场 / 指纹在线同步)。默认冻结, 改用本地导入 / 内网源。
  remoteCloudSync: false,
  // 外部资产页 Map 入口。仅控制 UI，修改后需重新构建，不是权限开关。
  assetMapEntry: false
}

export default features
