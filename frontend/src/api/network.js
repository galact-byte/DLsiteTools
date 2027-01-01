function appApi() {
  return typeof window !== 'undefined' ? window?.go?.main?.App : undefined
}

function missingBinding(name) {
  return Promise.reject(new Error(`网络接口尚未就绪：缺少 ${name}`))
}

function callApp(name, ...args) {
  const fn = appApi()?.[name]
  if (typeof fn !== 'function') return missingBinding(name)
  return fn(...args)
}

export function GetNetworkSettings() {
  return callApp('GetNetworkSettings')
}

export function SaveNetworkSettings(settings) {
  return callApp('SaveNetworkSettings', settings)
}

export function TestProxyConnection() {
  return callApp('TestProxyConnection')
}
