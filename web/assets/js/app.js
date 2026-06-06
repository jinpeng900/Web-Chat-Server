(function (window) {
  "use strict";

  var userPill = document.getElementById("userPill");
  var logoutLink = document.getElementById("logoutLink");
  var profileModal = document.getElementById("profileModal");
  var closeProfileBtn = document.getElementById("closeProfileBtn");
  var profileForm = document.getElementById("profileForm");
  var profileAvatarFile = document.getElementById("profileAvatarFile");
  var deleteAvatarBtn = document.getElementById("deleteAvatarBtn");
  var profileMessage = document.getElementById("profileMessage");
  var saveProfileBtn = document.getElementById("saveProfileBtn");
  var currentUser = null;
  var draftAvatarURL = "";

  function redirectToLogin() {
    window.location.href = "../auth/login.html";
  }

  function text(id, value) {
    var el = document.getElementById(id);
    if (el) {
      el.value = value || "";
    }
  }

  function value(id) {
    var el = document.getElementById(id);
    return el ? el.value.trim() : "";
  }

  function initials(user) {
    var source = (user && (user.nickname || user.username)) || "我";
    var first = source.trim().charAt(0) || "我";
    if (/^[a-z]$/.test(first)) {
      return first.toUpperCase();
    }
    return first;
  }

  function escapeHTML(value) {
    return String(value || "").replace(/[&<>"']/g, function (ch) {
      return {
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
      }[ch];
    });
  }

  function avatarHTML(user, className) {
    var label = initials(user);
    if (user && user.avatar_url) {
      return '<span class="' + className + '"><img src="' + escapeHTML(user.avatar_url) + '" alt="' + escapeHTML(label) + '"></span>';
    }
    return '<span class="' + className + '">' + escapeHTML(label) + "</span>";
  }

  function setProfileMessage(message, type) {
    if (!profileMessage) {
      return;
    }
    profileMessage.textContent = message || "";
    profileMessage.className = "profile-message" + (type ? " " + type : "");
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

  function renderUser(user) {
    if (!userPill) {
      return;
    }
    var name = (user && (user.nickname || user.username)) || "个人资料";
    userPill.innerHTML = avatarHTML(user, "pill-avatar");
    userPill.title = name + " - 个人资料";
    userPill.setAttribute("aria-label", "打开" + name + "的个人资料");
  }

  function renderProfileAvatar(user) {
    var preview = document.getElementById("profileAvatarPreview");
    if (!preview) {
      return;
    }
    preview.innerHTML = "";
    if (user && user.avatar_url) {
      var img = document.createElement("img");
      img.alt = initials(user);
      img.src = user.avatar_url;
      preview.appendChild(img);
      return;
    }
    preview.textContent = initials(user);
  }

  function fillProfile(user) {
    currentUser = user;
    window.ChatApp.currentUser = user;
    draftAvatarURL = user.avatar_url || "";
    text("profileUsername", user.username);
    text("profileNickname", user.nickname);
    text("profileBio", user.bio);
    renderUser(user);
    renderProfileAvatar(user);
  }

  function openProfile() {
    if (!currentUser || !profileModal) {
      return;
    }
    fillProfile(currentUser);
    setProfileMessage("");
    profileModal.hidden = false;
  }

  function closeProfile() {
    if (profileModal) {
      profileModal.hidden = true;
    }
  }

  function loadMe() {
    return ChatAPI.request("/api/users/me").then(function (result) {
      if (!result || result.code !== 0) {
        ChatAPI.clearToken();
        redirectToLogin();
        return null;
      }
      fillProfile(result.data || {});
      return result.data;
    });
  }

  function bindProfile() {
    if (!userPill || !profileModal) {
      return;
    }
    userPill.addEventListener("click", openProfile);
    closeProfileBtn.addEventListener("click", closeProfile);
    profileModal.addEventListener("click", function (event) {
      if (event.target === profileModal) {
        closeProfile();
      }
    });
    profileAvatarFile.addEventListener("change", function () {
      var file = profileAvatarFile.files && profileAvatarFile.files[0];
      if (!file) {
        return;
      }
      if (!/^image\/(png|jpeg|webp)$/.test(file.type)) {
        profileAvatarFile.value = "";
        setProfileMessage("头像只能选择 PNG、JPG 或 WebP 图片。", "error");
        return;
      }
      if (file.size > 2 * 1024 * 1024) {
        profileAvatarFile.value = "";
        setProfileMessage("头像原图不能超过 2 MB。", "error");
        return;
      }

      setProfileMessage("正在上传头像...");
      ChatAPI.upload("/api/avatars/upload", "avatar", file).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "头像上传失败");
        }
        draftAvatarURL = result.data.avatar_url || "";
        currentUser.avatar_url = draftAvatarURL;
        renderProfileAvatar(currentUser);
        renderUser(currentUser);
        setProfileMessage("头像已上传，保存资料后生效。", "success");
      }).catch(function (error) {
        setProfileMessage(error.message || "头像上传失败。", "error");
      }).finally(function () {
        profileAvatarFile.value = "";
      });
    });
    deleteAvatarBtn.addEventListener("click", function () {
      setBusy(deleteAvatarBtn, true, "正在删除");
      ChatAPI.del("/api/users/me/avatar").then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "删除头像失败");
        }
        currentUser = result.data || currentUser;
        draftAvatarURL = "";
        fillProfile(currentUser);
        setProfileMessage("头像已删除。", "success");
      }).catch(function (error) {
        setProfileMessage(error.message || "删除头像失败。", "error");
      }).finally(function () {
        setBusy(deleteAvatarBtn, false);
      });
    });
    profileForm.addEventListener("submit", function (event) {
      event.preventDefault();

      var username = value("profileUsername");
      var nickname = value("profileNickname");
      var bio = value("profileBio");

      if (!/^[A-Za-z0-9_]{4,32}$/.test(username)) {
        setProfileMessage("用户名需要 4 到 32 位，只能包含字母、数字和下划线。", "error");
        return;
      }
      if (!nickname) {
        setProfileMessage("请输入昵称。", "error");
        return;
      }

      setBusy(saveProfileBtn, true, "正在保存");
      ChatAPI.put("/api/users/me", {
        username: username,
        nickname: nickname,
        bio: bio,
        avatar_url: draftAvatarURL
      }).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "保存失败");
        }
        currentUser = result.data || currentUser;
        fillProfile(currentUser);
        setProfileMessage("资料已保存。", "success");
      }).catch(function (error) {
        setProfileMessage(error.message || "保存失败。", "error");
      }).finally(function () {
        setBusy(saveProfileBtn, false);
      });
    });
  }

  if (!ChatAPI.getToken()) {
    redirectToLogin();
    return;
  }

  bindProfile();
  loadMe().catch(function () {
    if (userPill) {
      userPill.textContent = "后端未连接";
    }
  });

  logoutLink.addEventListener("click", function (event) {
    event.preventDefault();
    ChatAPI.clearToken();
    redirectToLogin();
  });

  window.ChatApp = {
    currentUser: currentUser,
    avatarHTML: avatarHTML,
    escapeHTML: escapeHTML,
    setBusy: setBusy,
    loadMe: loadMe
  };
})(window);
