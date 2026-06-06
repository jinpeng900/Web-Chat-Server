(function () {
  "use strict";

  var groupKeyword = document.getElementById("groupKeyword");
  var searchGroupBtn = document.getElementById("searchGroupBtn");
  var refreshGroupsBtn = document.getElementById("refreshGroupsBtn");
  var groupSearchList = document.getElementById("groupSearchList");
  var myGroupList = document.getElementById("myGroupList");
  var groupPageMessage = document.getElementById("groupPageMessage");
  var createGroupForm = document.getElementById("createGroupForm");
  var createGroupName = document.getElementById("createGroupName");
  var createGroupNotice = document.getElementById("createGroupNotice");
  var createFriendList = document.getElementById("createFriendList");
  var reloadCreateFriendsBtn = document.getElementById("reloadCreateFriendsBtn");
  var submitCreateGroupBtn = document.getElementById("submitCreateGroupBtn");
  var groupPreviewModal = document.getElementById("groupPreviewModal");
  var groupPreviewBody = document.getElementById("groupPreviewBody");
  var closeGroupPreviewBtn = document.getElementById("closeGroupPreviewBtn");
  var openGroupChatBtn = document.getElementById("openGroupChatBtn");
  var selectedGroup = null;

  function setMessage(message, type) {
    groupPageMessage.textContent = message || "";
    groupPageMessage.className = "profile-message" + (type ? " " + type : "");
  }

  function escapeHTML(value) {
    return window.ChatApp.escapeHTML(value);
  }

  function groupAvatarHTML(group, className) {
    return window.ChatApp.avatarHTML({
      nickname: group.name || "群",
      avatar_url: group.avatar_url || ""
    }, className);
  }

  function groupItemHTML(group) {
    var status = group.status === 2 ? "已解散" : (group.member_count || 0) + " 人";
    return groupAvatarHTML(group, "pill-avatar") +
      '<div class="friend-name"><strong>' + escapeHTML(group.name || "群聊") + '</strong><span>群号 ' +
      escapeHTML(group.group_no || "") + " · " + escapeHTML(status) + '</span></div>';
  }

  function renderGroups(target, groups, emptyText) {
    target.innerHTML = "";
    if (!groups || groups.length === 0) {
      target.innerHTML = '<p class="empty-list">' + escapeHTML(emptyText) + '</p>';
      return;
    }
    groups.forEach(function (group) {
      var item = document.createElement("div");
      item.className = "friend-item clickable";
      item.setAttribute("data-preview-group", group.id);
      item.innerHTML = groupItemHTML(group);
      target.appendChild(item);
    });
  }

  function renderFriends(friends) {
    createFriendList.innerHTML = "";
    if (!friends || friends.length === 0) {
      createFriendList.innerHTML = '<p class="empty-list">暂无好友可邀请。</p>';
      return;
    }
    friends.forEach(function (friend) {
      var label = document.createElement("label");
      label.className = "friend-item selectable-item";
      label.innerHTML = window.ChatApp.avatarHTML(friend, "pill-avatar") +
        '<div class="friend-name"><strong>' + escapeHTML(friend.nickname || friend.username || "好友") +
        '</strong><span>@' + escapeHTML(friend.username || "") + '</span></div>' +
        '<input type="checkbox" value="' + friend.id + '">';
      createFriendList.appendChild(label);
    });
  }

  function selectedFriendIDs() {
    return Array.prototype.slice.call(createFriendList.querySelectorAll("input[type=checkbox]:checked")).map(function (input) {
      return Number(input.value);
    }).filter(Boolean);
  }

  function loadGroups() {
    return ChatAPI.request("/api/groups").then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "群聊列表加载失败");
      }
      renderGroups(myGroupList, result.data.list || [], "暂无群聊");
      return result.data.list || [];
    }).catch(function (error) {
      setMessage(error.message || "群聊列表加载失败。", "error");
      return [];
    });
  }

  function loadFriends() {
    createFriendList.innerHTML = '<p class="empty-list">正在加载好友...</p>';
    return ChatAPI.request("/api/friends").then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "好友列表加载失败");
      }
      renderFriends(result.data.list || []);
    }).catch(function (error) {
      createFriendList.innerHTML = '<p class="empty-list">' + escapeHTML(error.message || "好友列表加载失败") + '</p>';
    });
  }

  function searchGroups() {
    var keyword = groupKeyword.value.trim();
    if (!keyword) {
      setMessage("请输入群名或群号。", "error");
      return;
    }
    setMessage("正在搜索...");
    ChatAPI.request("/api/groups/search?keyword=" + encodeURIComponent(keyword)).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "搜索失败");
      }
      renderGroups(groupSearchList, result.data.list || [], "暂无搜索结果");
      setMessage("");
    }).catch(function (error) {
      setMessage(error.message || "搜索失败。", "error");
    });
  }

  function openPreview(groupID) {
    ChatAPI.request("/api/groups/" + groupID).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "群资料加载失败");
      }
      selectedGroup = result.data || {};
      groupPreviewBody.innerHTML =
        groupAvatarHTML(selectedGroup, "profile-avatar") +
        '<h3>' + escapeHTML(selectedGroup.name || "群聊") + '</h3>' +
        '<div class="friend-preview-meta">' +
        '<span>群号：' + escapeHTML(selectedGroup.group_no || "") + '</span>' +
        '<span>成员：' + escapeHTML(String(selectedGroup.member_count || 0)) + ' 人</span>' +
        '<span>' + escapeHTML(selectedGroup.notice || "暂无群公告") + '</span>' +
        '<span>状态：' + escapeHTML(selectedGroup.status === 2 ? "已解散" : "正常") + '</span>' +
        '</div>';
      openGroupChatBtn.disabled = !selectedGroup.conversation_id;
      groupPreviewModal.hidden = false;
    }).catch(function (error) {
      setMessage(error.message || "群资料加载失败。", "error");
    });
  }

  function bindGroupList(list) {
    list.addEventListener("click", function (event) {
      var target = event.target.closest("[data-preview-group]");
      if (!target) {
        return;
      }
      openPreview(Number(target.getAttribute("data-preview-group")));
    });
  }

  searchGroupBtn.addEventListener("click", searchGroups);
  groupKeyword.addEventListener("keydown", function (event) {
    if (event.key === "Enter") {
      event.preventDefault();
      searchGroups();
    }
  });

  refreshGroupsBtn.addEventListener("click", function () {
    setMessage("正在刷新...");
    Promise.all([loadGroups(), loadFriends()]).then(function () {
      setMessage("已刷新。", "success");
    });
  });

  reloadCreateFriendsBtn.addEventListener("click", function () {
    loadFriends();
  });

  createGroupForm.addEventListener("submit", function (event) {
    event.preventDefault();
    var name = createGroupName.value.trim();
    var notice = createGroupNotice.value.trim();
    if (!name) {
      setMessage("请输入群名。", "error");
      return;
    }
    window.ChatApp.setBusy(submitCreateGroupBtn, true, "正在创建");
    ChatAPI.post("/api/groups", {
      name: name,
      notice: notice,
      member_ids: selectedFriendIDs()
    }).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "创建群失败");
      }
      createGroupName.value = "";
      createGroupNotice.value = "";
      setMessage("群聊已创建。", "success");
      loadGroups();
      loadFriends();
      openPreview(result.data.id);
    }).catch(function (error) {
      setMessage(error.message || "创建群失败。", "error");
    }).finally(function () {
      window.ChatApp.setBusy(submitCreateGroupBtn, false);
    });
  });

  closeGroupPreviewBtn.addEventListener("click", function () {
    groupPreviewModal.hidden = true;
  });

  groupPreviewModal.addEventListener("click", function (event) {
    if (event.target === groupPreviewModal) {
      groupPreviewModal.hidden = true;
    }
  });

  openGroupChatBtn.addEventListener("click", function () {
    if (!selectedGroup || !selectedGroup.conversation_id) {
      return;
    }
    window.location.href = "chat.html?conversation_id=" + encodeURIComponent(selectedGroup.conversation_id);
  });

  bindGroupList(groupSearchList);
  bindGroupList(myGroupList);
  Promise.all([loadGroups(), loadFriends()]);
})();
