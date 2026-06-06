(function (window) {
  "use strict";

  var TOKEN_KEY = "access_token";

  function getToken() {
    return localStorage.getItem(TOKEN_KEY) || "";
  }

  function setToken(token) {
    localStorage.setItem(TOKEN_KEY, token);
  }

  function clearToken() {
    localStorage.removeItem(TOKEN_KEY);
  }

  function request(path, options) {
    var opts = options || {};
    var headers = opts.headers || {};
    var token = getToken();

    if (!(opts.body instanceof FormData)) {
      headers["Content-Type"] = "application/json";
    }

    if (token) {
      headers["Authorization"] = "Bearer " + token;
    }

    return fetch(path, {
      method: opts.method || "GET",
      headers: headers,
      body: opts.body,
      credentials: "same-origin"
    }).then(function (response) {
      return response.json().catch(function () {
        return {
          code: response.ok ? 0 : response.status,
          message: response.ok ? "ok" : "服务响应格式错误",
          data: null
        };
      });
    }).catch(function () {
      return {
        code: -1,
        message: "无法连接 api-server",
        data: null
      };
    });
  }

  function post(path, data) {
    return request(path, {
      method: "POST",
      body: JSON.stringify(data || {})
    });
  }

  function put(path, data) {
    return request(path, {
      method: "PUT",
      body: JSON.stringify(data || {})
    });
  }

  function del(path) {
    return request(path, {
      method: "DELETE"
    });
  }

  function upload(path, fieldName, file, fields) {
    var form = new FormData();
    form.append(fieldName, file);
    Object.keys(fields || {}).forEach(function (key) {
      form.append(key, fields[key]);
    });
    return request(path, {
      method: "POST",
      body: form
    });
  }

  window.ChatAPI = {
    getToken: getToken,
    setToken: setToken,
    clearToken: clearToken,
    request: request,
    post: post,
    put: put,
    del: del,
    upload: upload
  };
})(window);
