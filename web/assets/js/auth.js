(function () {
  "use strict";

  var page = document.body.getAttribute("data-auth-page");
  var messageEl = document.getElementById("formMessage");
  var apiStateEl = document.getElementById("apiState");
  var selectedAvatarFile = null;

  function setMessage(text, type) {
    if (!messageEl) {
      return;
    }
    messageEl.textContent = text || "";
    messageEl.className = "form-message" + (type ? " " + type : "");
  }

  function setBusy(button, busy, text) {
    if (!button) {
      return;
    }
    button.disabled = busy;
    if (busy) {
      button.dataset.label = button.textContent;
      button.textContent = text || "处理中";
      return;
    }
    button.textContent = button.dataset.label || button.textContent;
  }

  function value(id) {
    var el = document.getElementById(id);
    return el ? el.value.trim() : "";
  }

  function validateUsername(username) {
    return /^[A-Za-z0-9_]{4,32}$/.test(username);
  }

  function validatePassword(password) {
    return password.length >= 6;
  }

  function avatarLabel(username, nickname) {
    var source = nickname || username || "头像";
    return source.slice(0, 2);
  }

  function renderAvatarPreview(file, username, nickname) {
    var preview = document.getElementById("registerAvatarPreview");
    if (!preview) {
      return;
    }
    preview.innerHTML = "";
    if (!file) {
      preview.textContent = avatarLabel(username, nickname);
      return;
    }

    var img = document.createElement("img");
    img.alt = "头像预览";
    img.src = URL.createObjectURL(file);
    img.onload = function () {
      URL.revokeObjectURL(img.src);
    };
    preview.appendChild(img);
  }

  function bindPasswordToggles() {
    document.querySelectorAll("[data-toggle-password]").forEach(function (button) {
      button.addEventListener("click", function () {
        var input = document.getElementById(button.getAttribute("data-toggle-password"));
        if (!input) {
          return;
        }
        input.type = input.type === "password" ? "text" : "password";
      });
    });
  }

  function bindLogin() {
    var form = document.getElementById("loginForm");
    var submit = document.getElementById("submitBtn");

    if (!form) {
      return;
    }

    form.addEventListener("submit", function (event) {
      event.preventDefault();

      var username = value("username");
      var password = value("password");

      if (!username || !password) {
        setMessage("请输入用户名和密码。", "error");
        return;
      }

      setBusy(submit, true, "正在登录");
      setMessage("正在连接 api-server...");

      ChatAPI.post("/api/login", {
        username: username,
        password: password
      }).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "登录失败");
        }

        var token = result.data && result.data.access_token;
        if (!token) {
          throw new Error("登录响应缺少 access_token");
        }

        ChatAPI.setToken(token);
        setMessage("登录成功，正在进入聊天界面。", "success");
        window.setTimeout(function () {
          window.location.href = "../main/chat.html";
        }, 360);
      }).catch(function (error) {
        setMessage(error.message || "登录失败，请稍后重试。", "error");
      }).finally(function () {
        setBusy(submit, false);
      });
    });
  }

  function bindRegister() {
    var form = document.getElementById("registerForm");
    var submit = document.getElementById("submitBtn");
    var avatarFile = document.getElementById("avatarFile");
    var clearAvatar = document.getElementById("clearAvatarBtn");

    if (!form) {
      return;
    }

    renderAvatarPreview(null, "", "");

    ["username", "nickname"].forEach(function (id) {
      var input = document.getElementById(id);
      if (!input) {
        return;
      }
      input.addEventListener("input", function () {
        if (!selectedAvatarFile) {
          renderAvatarPreview(null, value("username"), value("nickname"));
        }
      });
    });

    if (avatarFile) {
      avatarFile.addEventListener("change", function () {
        var file = avatarFile.files && avatarFile.files[0];
        if (!file) {
          selectedAvatarFile = null;
          renderAvatarPreview(null, value("username"), value("nickname"));
          return;
        }
        if (!/^image\/(png|jpeg|webp)$/.test(file.type)) {
          selectedAvatarFile = null;
          avatarFile.value = "";
          setMessage("头像只能选择 PNG、JPG 或 WebP 图片。", "error");
          renderAvatarPreview(null, value("username"), value("nickname"));
          return;
        }
        if (file.size > 2 * 1024 * 1024) {
          selectedAvatarFile = null;
          avatarFile.value = "";
          setMessage("头像原图不能超过 2 MB。", "error");
          renderAvatarPreview(null, value("username"), value("nickname"));
          return;
        }
        selectedAvatarFile = file;
        setMessage("");
        renderAvatarPreview(file, value("username"), value("nickname"));
      });
    }

    if (clearAvatar) {
      clearAvatar.addEventListener("click", function () {
        selectedAvatarFile = null;
        if (avatarFile) {
          avatarFile.value = "";
        }
        renderAvatarPreview(null, value("username"), value("nickname"));
      });
    }

    form.addEventListener("submit", function (event) {
      event.preventDefault();

      var username = value("username");
      var nickname = value("nickname");
      var password = value("password");
      var confirmPassword = value("confirmPassword");

      if (!validateUsername(username)) {
        setMessage("用户名需要 4 到 32 位，只能包含字母、数字和下划线。", "error");
        return;
      }

      if (!nickname) {
        setMessage("请输入昵称。", "error");
        return;
      }

      if (!validatePassword(password)) {
        setMessage("密码至少需要 6 位。", "error");
        return;
      }

      if (password !== confirmPassword) {
        setMessage("两次输入的密码不一致。", "error");
        return;
      }

      setBusy(submit, true, "正在注册");
      setMessage(selectedAvatarFile ? "正在上传头像..." : "正在创建账号...");

      var uploadTask = selectedAvatarFile
        ? ChatAPI.upload("/api/avatars/upload", "avatar", selectedAvatarFile).then(function (uploadResult) {
          setMessage("头像上传完成，正在创建账号...");
          return uploadResult;
        })
        : Promise.resolve({ code: 0, data: { avatar_url: "" } });

      uploadTask.then(function (uploadResult) {
        if (!uploadResult || uploadResult.code !== 0) {
          throw new Error(uploadResult && uploadResult.message ? uploadResult.message : "头像上传失败");
        }

        return ChatAPI.post("/api/register", {
          username: username,
          password: password,
          nickname: nickname,
          avatar_url: uploadResult.data && uploadResult.data.avatar_url ? uploadResult.data.avatar_url : ""
        });
      }).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "注册失败");
        }

        setMessage("注册成功，正在返回登录界面。", "success");
        window.setTimeout(function () {
          window.location.href = "login.html";
        }, 720);
      }).catch(function (error) {
        setMessage(error.message || "注册失败，请稍后重试。", "error");
      }).finally(function () {
        setBusy(submit, false);
      });
    });
  }

  function bindForgot() {
    var form = document.getElementById("forgotForm");
    var submit = document.getElementById("submitBtn");
    var requestReset = document.getElementById("requestResetBtn");

    if (!form) {
      return;
    }

    requestReset.addEventListener("click", function () {
      var username = value("username");
      if (!validateUsername(username)) {
        setMessage("请输入正确的用户名后再发送重置请求。", "error");
        return;
      }

      setBusy(requestReset, true, "正在发送");
      setMessage("正在提交重置请求...");

      ChatAPI.post("/api/password/forgot", {
        username: username
      }).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "重置请求失败");
        }
        setMessage("重置请求已提交，请填写验证码和新密码。", "success");
      }).catch(function (error) {
        setMessage(error.message || "重置请求失败，后端接口实现后可用。", "error");
      }).finally(function () {
        setBusy(requestReset, false);
      });
    });

    form.addEventListener("submit", function (event) {
      event.preventDefault();

      var username = value("username");
      var resetCode = value("resetCode");
      var newPassword = value("newPassword");

      if (!validateUsername(username)) {
        setMessage("请输入正确的用户名。", "error");
        return;
      }

      if (!resetCode) {
        setMessage("请输入重置验证码。", "error");
        return;
      }

      if (!validatePassword(newPassword)) {
        setMessage("新密码至少需要 6 位。", "error");
        return;
      }

      setBusy(submit, true, "正在重置");
      setMessage("正在重置密码...");

      ChatAPI.post("/api/password/reset", {
        username: username,
        reset_code: resetCode,
        new_password: newPassword
      }).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "密码重置失败");
        }
        setMessage("密码已重置，正在返回登录。", "success");
        window.setTimeout(function () {
          window.location.href = "login.html";
        }, 720);
      }).catch(function (error) {
        setMessage(error.message || "密码重置失败，后端接口实现后可用。", "error");
      }).finally(function () {
        setBusy(submit, false);
      });
    });
  }

  function checkAPIState() {
    if (!apiStateEl) {
      return;
    }

    ChatAPI.request("/api/users/me").then(function (result) {
      apiStateEl.textContent = result && result.code === 0 ? "已连接" : "等待登录";
    }).catch(function () {
      apiStateEl.textContent = "未连接";
    });
  }

  bindPasswordToggles();
  bindLogin();
  bindRegister();
  bindForgot();
  checkAPIState();
})();
