// alpha.36 runtime JS 中存在 ByteSlice，但 .d.ts 声明缺失
// 使用独立模块文件增强
export {}

declare module '@wailsio/runtime' {
  export namespace Create {
    function ByteSlice(source: any): string
  }
}
