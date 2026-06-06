(function () {
  "use strict";

  var percentEl = document.getElementById("loadPercent");
  var stateEl = document.getElementById("loadState");
  var progressEl = document.querySelector(".ring-progress");

  var progress = 0;
  var tokenValid = false;
  var authChecked = false;
  var minLoadDone = false;

  function setProgress(value) {
    progress = Math.max(progress, Math.min(100, value));
    percentEl.textContent = Math.round(progress) + "%";
    progressEl.style.setProperty("--progress", progress);
  }

  function getToken() {
    return localStorage.getItem("access_token") || "";
  }

  function clearToken() {
    localStorage.removeItem("access_token");
  }

  function checkAuth() {
    var token = getToken();

    if (!token) {
      tokenValid = false;
      authChecked = true;
      return;
    }

    stateEl.textContent = "正在校验登录状态";

    fetch("/api/users/me", {
      method: "GET",
      headers: {
        "Authorization": "Bearer " + token
      }
    })
      .then(function (response) {
        if (!response.ok) {
          throw new Error("invalid token");
        }
        return response.json();
      })
      .then(function (result) {
        tokenValid = result && result.code === 0;
        if (!tokenValid) {
          clearToken();
        }
      })
      .catch(function () {
        tokenValid = false;
        clearToken();
      })
      .finally(function () {
        authChecked = true;
      });
  }

  function finishWhenReady() {
    if (!minLoadDone || !authChecked) {
      return;
    }

    stateEl.textContent = tokenValid ? "即将进入聊天界面" : "即将进入登录界面";

    window.setTimeout(function () {
      window.location.href = tokenValid ? "main/chat.html" : "auth/login.html";
    }, 320);
  }

  function startLoader() {
    var timer = window.setInterval(function () {
      var next = progress + (progress < 70 ? 4 : 2);
      setProgress(next);

      if (progress >= 100) {
        window.clearInterval(timer);
        minLoadDone = true;
        finishWhenReady();
      }
    }, 70);
  }

  checkAuth();
  startLoader();

  var readyTimer = window.setInterval(function () {
    if (authChecked) {
      window.clearInterval(readyTimer);
    }
    finishWhenReady();
  }, 80);
})();
