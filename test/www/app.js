/* 前端 JS 路由：任意路径（含 /hello、/hello/{info}、/api/xxx 等不存在的路径）都会被 web
   模式兜底到 index.html，由这里按 location.pathname 决定渲染什么 */
(function () {
  'use strict';

  const view = document.getElementById('view');

  function renderHome() {
    view.innerHTML =
      '<h2>首页</h2>' +
      '<p>上方几个子页面分别验证不同能力：</p>' +
      '<ul>' +
      '<li><code>/fs</code> —— 服务端系统文件映射（fs 模式，目录列表 + 只读下载）</li>' +
      '<li><code>/hello</code> —— 前端 JS 路由静态页</li>' +
      '<li><code>/hello/{info}</code> —— 动态路由：URL 里的 info 段会显示在子页面上，试试 <a href="/hello/world" data-route>/hello/world</a></li>' +
      '</ul>';
  }

  function renderHello() {
    view.innerHTML =
      '<h2>hello</h2>' +
      '<p>hello！这一页由前端 JS 路由渲染：web 模式把未命中路径一律兜底到 index.html（/ 挂载点），本文件按 <code>location.pathname</code> 渲染对应视图。</p>' +
      '<p>再深一层：<a href="/hello/world" data-route>/hello/world</a>、<a href="/hello/fs_server" data-route>/hello/fs_server</a> —— 动态段 info 会显示在子页面上。</p>' +
      '<p><a href="/" data-route>返回首页</a>，或访问 <a href="/fs">/fs</a> 查看服务端文件映射。</p>';
  }

  // 动态路由 /hello/{info}：info 来自 URL，必须按纯文本插入，避免注入
  function renderHelloInfo(info) {
    view.innerHTML = '';

    const h2 = document.createElement('h2');
    h2.textContent = 'hello / ' + info;

    const p1 = document.createElement('p');
    p1.textContent = '动态路由参数 info：';
    const code = document.createElement('code');
    code.textContent = info;
    p1.appendChild(code);

    const p2 = document.createElement('p');
    const a = document.createElement('a');
    a.href = '/hello';
    a.setAttribute('data-route', '');
    a.textContent = '返回 /hello';
    p2.appendChild(a);
    p2.appendChild(document.createTextNode('，或 '));
    const a2 = document.createElement('a');
    a2.href = '/';
    a2.setAttribute('data-route', '');
    a2.textContent = '返回首页';
    p2.appendChild(a2);

    view.appendChild(h2);
    view.appendChild(p1);
    view.appendChild(p2);
  }

  function renderUnknown() {
    view.innerHTML =
      '<h2>由前端处理</h2>' +
      '<p><code>' + location.pathname + '</code> 在服务器上没有对应文件，已被兜底回 / 挂载点，由前端 JS 接管；本示例未定义该路径的视图。</p>' +
      '<p><a href="/" data-route>返回首页</a></p>';
  }

  function on_route() {
    const path = location.pathname;

    // 动态路由：/hello/{info}
    const m = path.match(/^\/hello\/(.+)$/);
    if (m) {
      renderHelloInfo(decodeURIComponent(m[1]));
      return;
    }

    // 静态路由表
    const render = {
      '/': renderHome,
      '/hello': renderHello,
    }[path] || renderUnknown;
    render();
    // /fs 等服务端映射的页面不含本脚本，不会进入这里
  }

  // 拦截带 data-route 的链接：pushState 切换视图，不产生服务器请求
  document.addEventListener('click', (e) => {
    const a = e.target.closest('a[data-route]');
    if (!a) return;
    e.preventDefault();
    history.pushState(null, '', a.getAttribute('href'));
    on_route();
  });

  // 浏览器前进/后退
  window.addEventListener('popstate', on_route);

  on_route();
})();
