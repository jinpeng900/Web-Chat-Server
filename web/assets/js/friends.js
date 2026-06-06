(function () {
  "use strict";

  var friendKeyword = document.getElementById("friendKeyword");
  var searchFriendBtn = document.getElementById("searchFriendBtn");
  var refreshFriendsBtn = document.getElementById("refreshFriendsBtn");
  var searchResultList = document.getElementById("searchResultList");
  var receivedRequestList = document.getElementById("receivedRequestList");
  var friendList = document.getElementById("friendList");
  var friendMessage = document.getElementById("friendMessage");
  var friendPreviewModal = document.getElementById("friendPreviewModal");
  var friendPreviewBody = document.getElementById("friendPreviewBody");
  var closeFriendPreviewBtn = document.getElementById("closeFriendPreviewBtn");
  var messageFriendBtn = document.getElementById("messageFriendBtn");
  var selectedFriend = null;

  function setFriendMessage(message, type) {
    if (!friendMessage) {
      return;
    }
    friendMessage.textContent = message || "";
    friendMessage.className = "profile-message" + (type ? " " + type : "");
  }

  function escapeHTML(value) {
    return window.ChatApp.escapeHTML(value);
  }

  function itemHTML(user) {
    return window.ChatApp.avatarHTML(user, "pill-avatar") +
      '<div class="friend-name"><strong>' + escapeHTML(user.nickname || user.username || "用户") + '</strong><span>@' +
      escapeHTML(user.username || "") + '</span></div>';
  }

  function renderSearchResults(users) {
    searchResultList.innerHTML = "";
    if (!users || users.length === 0) {
      searchResultList.innerHTML = '<p class="empty-list">暂无搜索结果</p>';
      return;
    }
    users.forEach(function (user) {
      var item = document.createElement("div");
      item.className = "friend-item";
      item.innerHTML = itemHTML(user) +
        '<div class="friend-item-actions"><button class="mini-button" type="button" data-add-friend="' + user.id + '">发送申请</button></div>';
      searchResultList.appendChild(item);
    });
  }

  function renderRequests(requests) {
    receivedRequestList.innerHTML = "";
    if (!requests || requests.length === 0) {
      receivedRequestList.innerHTML = '<p class="empty-list">暂无待处理申请</p>';
      return;
    }
    requests.forEach(function (request) {
      var item = document.createElement("div");
      item.className = "friend-item";
      item.innerHTML = itemHTML(request.from_user || {}) +
        '<div class="friend-name"><span>' + escapeHTML(request.message || "请求添加你为好友") + '</span></div>' +
        '<div class="friend-item-actions">' +
        '<button class="mini-button" type="button" data-accept-request="' + request.id + '">同意</button>' +
        '<button class="mini-button danger" type="button" data-reject-request="' + request.id + '">拒绝</button>' +
        '</div>';
      receivedRequestList.appendChild(item);
    });
  }

  function renderFriends(friends) {
    friendList.innerHTML = "";
    if (!friends || friends.length === 0) {
      friendList.innerHTML = '<p class="empty-list">暂无好友</p>';
      return;
    }
    friends.forEach(function (friend) {
      var item = document.createElement("div");
      item.className = "friend-item clickable";
      item.setAttribute("data-preview-friend", friend.id);
      item.innerHTML = itemHTML(friend);
      friendList.appendChild(item);
    });
  }

  function renderFriendPreview(friend) {
    selectedFriend = friend;
    friendPreviewBody.innerHTML =
      window.ChatApp.avatarHTML(friend, "profile-avatar") +
      '<h3>' + escapeHTML(friend.nickname || friend.username || "好友") + '</h3>' +
      '<div class="friend-preview-meta">' +
      '<span>@' + escapeHTML(friend.username || "") + '</span>' +
      '<span>' + escapeHTML(friend.bio || "暂无个人简介") + '</span>' +
      '<span>添加时间：' + escapeHTML(friend.created_at || "") + '</span>' +
      '</div>';
    friendPreviewModal.hidden = false;
  }

  function loadFriends() {
    return Promise.all([
      ChatAPI.request("/api/friends"),
      ChatAPI.request("/api/friend-requests?type=received")
    ]).then(function (results) {
      if (results[0].code !== 0) {
        throw new Error(results[0].message || "好友列表加载失败");
      }
      if (results[1].code !== 0) {
        throw new Error(results[1].message || "好友申请加载失败");
      }
      renderFriends(results[0].data.list || []);
      renderRequests(results[1].data.list || []);
    }).catch(function (error) {
      setFriendMessage(error.message || "好友模块加载失败。", "error");
    });
  }

  function searchUsers() {
    var keyword = friendKeyword.value.trim();
    if (!keyword) {
      setFriendMessage("请输入用户名或昵称。", "error");
      return;
    }
    setFriendMessage("正在搜索...");
    ChatAPI.request("/api/users/search?keyword=" + encodeURIComponent(keyword)).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "搜索失败");
      }
      renderSearchResults(result.data.list || []);
      setFriendMessage("");
    }).catch(function (error) {
      setFriendMessage(error.message || "搜索失败。", "error");
    });
  }

  searchFriendBtn.addEventListener("click", searchUsers);
  friendKeyword.addEventListener("keydown", function (event) {
    if (event.key === "Enter") {
      event.preventDefault();
      searchUsers();
    }
  });

  refreshFriendsBtn.addEventListener("click", function () {
    setFriendMessage("正在刷新...");
    loadFriends().then(function () {
      setFriendMessage("已刷新。", "success");
    });
  });

  searchResultList.addEventListener("click", function (event) {
    var target = event.target.closest("[data-add-friend]");
    if (!target) {
      return;
    }
    var userID = Number(target.getAttribute("data-add-friend"));
    target.disabled = true;
    target.textContent = "已发送";
    ChatAPI.post("/api/friend-requests", {
      to_user_id: userID,
      message: "请求添加你为好友"
    }).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "发送申请失败");
      }
      setFriendMessage("好友申请已发送。", "success");
    }).catch(function (error) {
      target.disabled = false;
      target.textContent = "发送申请";
      setFriendMessage(error.message || "发送申请失败。", "error");
    });
  });

  receivedRequestList.addEventListener("click", function (event) {
    var accept = event.target.closest("[data-accept-request]");
    var reject = event.target.closest("[data-reject-request]");
    var id = accept ? accept.getAttribute("data-accept-request") : reject ? reject.getAttribute("data-reject-request") : "";
    if (!id) {
      return;
    }
    var action = accept ? "accept" : "reject";
    ChatAPI.post("/api/friend-requests/" + id + "/" + action, {}).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "处理申请失败");
      }
      setFriendMessage(accept ? "已同意好友申请。" : "已拒绝好友申请。", "success");
      loadFriends();
    }).catch(function (error) {
      setFriendMessage(error.message || "处理申请失败。", "error");
    });
  });

  friendList.addEventListener("click", function (event) {
    var target = event.target.closest("[data-preview-friend]");
    if (!target) {
      return;
    }
    var friendID = Number(target.getAttribute("data-preview-friend"));
    ChatAPI.request("/api/friends/" + friendID).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "好友资料加载失败");
      }
      renderFriendPreview(result.data || {});
    }).catch(function (error) {
      setFriendMessage(error.message || "好友资料加载失败。", "error");
    });
  });

  closeFriendPreviewBtn.addEventListener("click", function () {
    friendPreviewModal.hidden = true;
  });

  friendPreviewModal.addEventListener("click", function (event) {
    if (event.target === friendPreviewModal) {
      friendPreviewModal.hidden = true;
    }
  });

  messageFriendBtn.addEventListener("click", function () {
    if (!selectedFriend || !selectedFriend.id) {
      return;
    }
    window.location.href = "chat.html?friend_id=" + encodeURIComponent(selectedFriend.id);
  });

  loadFriends();
})();
