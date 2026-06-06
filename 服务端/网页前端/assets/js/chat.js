(function () {
  "use strict";

  var params = new URLSearchParams(window.location.search);
  var friendID = params.get("friend_id");
  var conversationID = params.get("conversation_id");
  var emptyState = document.getElementById("chatEmptyState");
  var chatPanel = document.getElementById("chatPanel");
  var chatPeerHead = document.getElementById("chatPeerHead");
  var messageList = document.getElementById("messageList");
  var messageForm = document.getElementById("messageForm");
  var messageInput = document.getElementById("messageInput");
  var chatMessage = document.getElementById("chatMessage");
  var conversationList = document.getElementById("conversationList");
  var refreshConversationsBtn = document.getElementById("refreshConversationsBtn");
  var createGroupBtn = document.getElementById("createGroupBtn");
  var groupModal = document.getElementById("groupModal");
  var closeGroupBtn = document.getElementById("closeGroupBtn");
  var groupTitle = document.getElementById("groupTitle");
  var groupForm = document.getElementById("groupForm");
  var groupName = document.getElementById("groupName");
  var groupNo = document.getElementById("groupNo");
  var groupNotice = document.getElementById("groupNotice");
  var groupAvatarPreview = document.getElementById("groupAvatarPreview");
  var groupAvatarUploadLabel = document.getElementById("groupAvatarUploadLabel");
  var groupAvatarFile = document.getElementById("groupAvatarFile");
  var groupInviteBlock = document.getElementById("groupInviteBlock");
  var groupFriendList = document.getElementById("groupFriendList");
  var reloadGroupFriendsBtn = document.getElementById("reloadGroupFriendsBtn");
  var groupMembersBlock = document.getElementById("groupMembersBlock");
  var groupMemberList = document.getElementById("groupMemberList");
  var dismissGroupBtn = document.getElementById("dismissGroupBtn");
  var saveGroupBtn = document.getElementById("saveGroupBtn");
  var groupMessage = document.getElementById("groupMessage");
  var userPreviewModal = document.getElementById("userPreviewModal");
  var userPreviewBody = document.getElementById("userPreviewBody");
  var closeUserPreviewBtn = document.getElementById("closeUserPreviewBtn");
  var addUserFriendBtn = document.getElementById("addUserFriendBtn");
  var messageUserBtn = document.getElementById("messageUserBtn");
  var userPreviewMessage = document.getElementById("userPreviewMessage");
  var imageInput = document.getElementById("imageInput");
  var videoInput = document.getElementById("videoInput");
  var fileInput = document.getElementById("fileInput");
  var dropHint = document.getElementById("dropHint");
  var activeConversation = null;
  var editingGroup = null;
  var currentGroupMemberIDs = {};
  var pendingGroupAvatarFile = null;
  var selectedUser = null;
  var socket = null;

  function setChatMessage(message, type) {
    if (!chatMessage) {
      return;
    }
    chatMessage.textContent = message || "";
    chatMessage.className = "profile-message" + (type ? " " + type : "");
  }

  function conversationName(conversation) {
    if (conversation && conversation.type === 2 && conversation.group) {
      return conversation.group.name || "群聊";
    }
    var peer = conversation && conversation.peer;
    return (peer && (peer.nickname || peer.username)) || "会话";
  }

  function conversationAvatar(conversation) {
    if (conversation && conversation.type === 2 && conversation.group) {
      return window.ChatApp.avatarHTML({
        nickname: conversation.group.name || "群",
        avatar_url: conversation.group.avatar_url || ""
      }, "pill-avatar");
    }
    return window.ChatApp.avatarHTML((conversation && conversation.peer) || {}, "pill-avatar");
  }

  function renderPeer(conversation) {
    if (conversation.type === 2 && conversation.group) {
      chatPeerHead.innerHTML = conversationAvatar(conversation) +
        '<div class="friend-name"><strong>' + window.ChatApp.escapeHTML(conversation.group.name || "群聊") + '</strong><span>群号 ' +
        window.ChatApp.escapeHTML(conversation.group.group_no || "") + " · " + window.ChatApp.escapeHTML(String(conversation.group.member_count || 0)) +
        ' 人</span></div><button class="outline-button" id="openGroupInfoBtn" type="button">群资料</button>';
      document.getElementById("openGroupInfoBtn").addEventListener("click", function () {
        openGroupModal(conversation.group);
      });
      return;
    }
    var peer = conversation.peer || {};
    chatPeerHead.innerHTML = window.ChatApp.avatarHTML(peer, "pill-avatar") +
      '<div class="friend-name"><strong>' + window.ChatApp.escapeHTML(peer.nickname || peer.username || "好友") + '</strong><span>@' +
      window.ChatApp.escapeHTML(peer.username || "") + '</span></div>';
  }

  function renderConversations(conversations) {
    conversationList.innerHTML = "";
    if (!conversations || conversations.length === 0) {
      conversationList.innerHTML = '<p class="empty-list">暂无会话</p>';
      return;
    }
    conversations.forEach(function (conversation) {
      var item = document.createElement("div");
      item.className = "friend-item conversation-item" + (activeConversation && activeConversation.id === conversation.id ? " active" : "");
      item.setAttribute("data-conversation-id", conversation.id);
      var meta = conversation.type === 2 && conversation.group ? "群聊 · " + (conversation.group.group_no || "") : (conversation.last_message || "暂无消息");
      var last = conversation.last_message || (conversation.type === 2 ? "暂无群消息" : "暂无消息");
      item.innerHTML = conversationAvatar(conversation) +
        '<div class="friend-name"><strong>' + window.ChatApp.escapeHTML(conversationName(conversation)) +
        '</strong><span>' + window.ChatApp.escapeHTML(last || meta) + '</span></div>' +
        '<button class="mini-button danger conversation-delete" type="button" data-delete-conversation="' + conversation.id + '">删除</button>';
      conversationList.appendChild(item);
    });
  }

  function renderMessages(messages) {
    messageList.innerHTML = "";
    if (!messages || messages.length === 0) {
      messageList.innerHTML = '<p class="empty-list">暂无消息，发送第一条消息开始聊天。</p>';
      return;
    }
    messages.forEach(function (message) {
      appendMessage(message);
    });
    messageList.scrollTop = messageList.scrollHeight;
  }

  function appendMessage(message) {
    var mine = window.ChatApp.currentUser && message.sender_id === window.ChatApp.currentUser.id;
    if (message.message_type === 5) {
      var system = document.createElement("div");
      system.className = "message-row system-row";
      system.innerHTML = '<div class="system-message-line">' + renderMessageContent(message) +
        '<span>' + window.ChatApp.escapeHTML(message.created_at || "") + '</span></div>';
      messageList.appendChild(system);
      messageList.scrollTop = messageList.scrollHeight;
      return;
    }
    var sender = message.sender || senderFromConversation(message);
    var row = document.createElement("div");
    row.className = "message-row" + (mine ? " mine" : "");
    row.__messageSender = sender;
    row.innerHTML = '<button class="message-avatar" type="button" data-user-id="' + window.ChatApp.escapeHTML(message.sender_id || "") + '">' +
      window.ChatApp.avatarHTML(sender, "pill-avatar") + '</button>' +
      '<div class="message-bubble' + (mine ? " mine" : "") + '">' + renderMessageContent(message) + '<span>' +
      window.ChatApp.escapeHTML(message.created_at || "") + '</span></div>';
    messageList.appendChild(row);
    messageList.scrollTop = messageList.scrollHeight;
  }

  function senderFromConversation(message) {
    if (window.ChatApp.currentUser && message.sender_id === window.ChatApp.currentUser.id) {
      return window.ChatApp.currentUser;
    }
    if (activeConversation && activeConversation.type === 1 && activeConversation.peer && activeConversation.peer.id === message.sender_id) {
      return activeConversation.peer;
    }
    return {
      id: message.sender_id,
      nickname: "用户" + (message.sender_id || ""),
      avatar_url: ""
    };
  }

  function renderMessageContent(message) {
    if (message.message_type === 1) {
      return '<div>' + window.ChatApp.escapeHTML(message.content || "") + '</div>';
    }
    if (message.message_type === 5) {
      var system = message.content || {};
      var text = typeof system === "string" ? system : system.text || "系统消息";
      return '<div class="system-message">' + window.ChatApp.escapeHTML(text) + '</div>';
    }
    var file = message.content || {};
    if (message.message_type === 2) {
      return '<div class="file-card"><a href="' + window.ChatApp.escapeHTML(file.url || "#") + '" target="_blank" rel="noreferrer">' +
        '<img src="' + window.ChatApp.escapeHTML(file.thumb_url || file.url || "") + '" alt="' + window.ChatApp.escapeHTML(file.original_name || "图片") + '"></a>' +
        '<a href="' + window.ChatApp.escapeHTML(file.url || "#") + '" target="_blank" rel="noreferrer">' + window.ChatApp.escapeHTML(file.original_name || "图片") + '</a></div>';
    }
    if (message.message_type === 3) {
      return '<div class="file-card"><video controls preload="metadata" src="' + window.ChatApp.escapeHTML(file.url || "") + '"></video>' +
        '<a href="' + window.ChatApp.escapeHTML(file.url || "#") + '" target="_blank" rel="noreferrer">' + window.ChatApp.escapeHTML(file.original_name || "视频") + '</a></div>';
    }
    return '<div class="file-card"><strong>' + window.ChatApp.escapeHTML(file.original_name || "文件") + '</strong>' +
      '<a href="' + window.ChatApp.escapeHTML(file.url || "#") + '" target="_blank" rel="noreferrer">下载文件</a></div>';
  }

  function setUserPreviewMessage(message, type) {
    if (!userPreviewMessage) {
      return;
    }
    userPreviewMessage.textContent = message || "";
    userPreviewMessage.className = "profile-message" + (type ? " " + type : "");
  }

  function renderUserPreview(user, isFriend) {
    selectedUser = user;
    userPreviewBody.innerHTML =
      window.ChatApp.avatarHTML(user, "profile-avatar") +
      '<h3>' + window.ChatApp.escapeHTML(user.nickname || user.username || "用户") + '</h3>' +
      '<div class="friend-preview-meta">' +
      '<span>@' + window.ChatApp.escapeHTML(user.username || "") + '</span>' +
      '<span>' + window.ChatApp.escapeHTML(user.bio || "暂无个人简介") + '</span>' +
      '</div>';
    var mine = window.ChatApp.currentUser && user.id === window.ChatApp.currentUser.id;
    addUserFriendBtn.hidden = mine || isFriend;
    messageUserBtn.hidden = mine || !isFriend;
    userPreviewModal.hidden = false;
  }

  function openUserPreview(userID) {
    userID = Number(userID);
    if (!userID) {
      return;
    }
    setUserPreviewMessage("正在加载资料...");
    if (window.ChatApp.currentUser && userID === window.ChatApp.currentUser.id) {
      renderUserPreview(window.ChatApp.currentUser, true);
      setUserPreviewMessage("");
      return;
    }
    ChatAPI.request("/api/friends/" + userID).then(function (result) {
      if (result && result.code === 0) {
        renderUserPreview(result.data || { id: userID }, true);
        setUserPreviewMessage("");
        return;
      }
      var fallback = findUserInMessages(userID) || { id: userID, nickname: "用户" + userID };
      renderUserPreview(fallback, false);
      setUserPreviewMessage("你们还不是好友。");
    }).catch(function () {
      var fallback = findUserInMessages(userID) || { id: userID, nickname: "用户" + userID };
      renderUserPreview(fallback, false);
      setUserPreviewMessage("你们还不是好友。");
    });
  }

  function findUserInMessages(userID) {
    var button = messageList.querySelector('[data-user-id="' + userID + '"]');
    if (!button) {
      return null;
    }
    var rows = Array.prototype.slice.call(messageList.children);
    for (var i = rows.length - 1; i >= 0; i--) {
      var row = rows[i];
      var avatar = row.querySelector('[data-user-id="' + userID + '"]');
      if (avatar && row.__messageSender) {
        return row.__messageSender;
      }
    }
    return null;
  }

  function connectWebSocket() {
    var token = ChatAPI.getToken();
    if (!token) {
      return;
    }
    var protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    socket = new WebSocket(protocol + "//" + window.location.host + "/ws?token=" + encodeURIComponent(token));

    socket.addEventListener("open", function () {
      setChatMessage("实时连接已建立。", "success");
    });

    socket.addEventListener("message", function (event) {
      var payload;
      try {
        payload = JSON.parse(event.data);
      } catch (err) {
        return;
      }
      if (payload.type === "chat_message") {
        var message = payload.data || {};
        if (activeConversation && message.conversation_id === activeConversation.id) {
          appendMessage(message);
        }
        loadConversations();
        return;
      }
      if (payload.type === "group_member_removed") {
        handleGroupMemberRemoved(payload.data || {});
      }
    });

    socket.addEventListener("close", function () {
      window.setTimeout(connectWebSocket, 1500);
    });
  }

  function handleGroupMemberRemoved(data) {
    var removedUserID = Number(data.removed_user_id || 0);
    var conversationID = Number(data.conversation_id || 0);
    var currentUserID = window.ChatApp.currentUser && window.ChatApp.currentUser.id;
    if (removedUserID === currentUserID) {
      if (activeConversation && activeConversation.id === conversationID) {
        activeConversation = null;
        chatPanel.hidden = true;
        emptyState.hidden = false;
        messageList.innerHTML = "";
        setChatMessage("你已被群主移出群聊。", "error");
      }
      if (editingGroup && editingGroup.id === Number(data.group_id || 0)) {
        closeGroupModal();
      }
      loadConversations();
      return;
    }
    if (editingGroup && editingGroup.id === Number(data.group_id || 0)) {
      loadGroupMembers(editingGroup.id).then(function () {
        if (canManageGroup(editingGroup)) {
          loadFriendChoices();
        }
      });
    }
    loadConversations();
  }

  function loadConversations() {
    return ChatAPI.request("/api/conversations").then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "会话列表加载失败");
      }
      renderConversations(result.data.list || []);
      return result.data.list || [];
    }).catch(function (error) {
      setChatMessage(error.message || "会话列表加载失败。", "error");
      return [];
    });
  }

  function loadMessages(conversation) {
    activeConversation = conversation;
    emptyState.hidden = true;
    chatPanel.hidden = false;
    renderPeer(conversation);
    setChatMessage("正在加载消息...");
    return ChatAPI.request("/api/conversations/" + conversation.id + "/messages").then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "消息加载失败");
      }
      renderMessages(result.data.list || []);
      setChatMessage("");
      loadConversations();
    }).catch(function (error) {
      setChatMessage(error.message || "消息加载失败。", "error");
    });
  }

  function openPrivateConversation(id) {
    setChatMessage("正在打开会话...");
    return ChatAPI.post("/api/conversations/private", {
      friend_id: Number(id)
    }).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "打开会话失败");
      }
      return loadMessages(result.data);
    }).catch(function (error) {
      setChatMessage(error.message || "打开会话失败。", "error");
    });
  }

  conversationList.addEventListener("click", function (event) {
    var deleteTarget = event.target.closest("[data-delete-conversation]");
    if (deleteTarget) {
      event.stopPropagation();
      var deleteID = Number(deleteTarget.getAttribute("data-delete-conversation"));
      if (!window.confirm("确定从会话列表删除这个会话吗？聊天记录不会被物理删除。")) {
        return;
      }
      ChatAPI.del("/api/conversations/" + deleteID).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "删除会话失败");
        }
        if (activeConversation && activeConversation.id === deleteID) {
          activeConversation = null;
          chatPanel.hidden = true;
          emptyState.hidden = false;
          messageList.innerHTML = "";
        }
        setChatMessage("会话已删除。", "success");
        loadConversations();
      }).catch(function (error) {
        setChatMessage(error.message || "删除会话失败。", "error");
      });
      return;
    }
    var target = event.target.closest("[data-conversation-id]");
    if (!target) {
      return;
    }
    var id = Number(target.getAttribute("data-conversation-id"));
    ChatAPI.request("/api/conversations").then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "会话加载失败");
      }
      var conversations = result.data.list || [];
      var selected = conversations.find(function (item) {
        return item.id === id;
      });
      if (selected) {
        loadMessages(selected);
      }
    }).catch(function (error) {
      setChatMessage(error.message || "会话加载失败。", "error");
    });
  });

  messageList.addEventListener("click", function (event) {
    var target = event.target.closest("[data-user-id]");
    if (!target) {
      return;
    }
    openUserPreview(target.getAttribute("data-user-id"));
  });

  closeUserPreviewBtn.addEventListener("click", function () {
    userPreviewModal.hidden = true;
  });

  userPreviewModal.addEventListener("click", function (event) {
    if (event.target === userPreviewModal) {
      userPreviewModal.hidden = true;
    }
  });

  addUserFriendBtn.addEventListener("click", function () {
    if (!selectedUser || !selectedUser.id) {
      return;
    }
    window.ChatApp.setBusy(addUserFriendBtn, true, "正在发送");
    ChatAPI.post("/api/friend-requests", {
      to_user_id: selectedUser.id,
      message: "你好，我想添加你为好友"
    }).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "好友申请发送失败");
      }
      addUserFriendBtn.hidden = true;
      setUserPreviewMessage("好友申请已发送。", "success");
    }).catch(function (error) {
      setUserPreviewMessage(error.message || "好友申请发送失败。", "error");
    }).finally(function () {
      window.ChatApp.setBusy(addUserFriendBtn, false);
    });
  });

  messageUserBtn.addEventListener("click", function () {
    if (!selectedUser || !selectedUser.id) {
      return;
    }
    window.location.href = "chat.html?friend_id=" + encodeURIComponent(selectedUser.id);
  });

  refreshConversationsBtn.addEventListener("click", function () {
    loadConversations();
  });

  function setGroupMessage(message, type) {
    if (!groupMessage) {
      return;
    }
    groupMessage.textContent = message || "";
    groupMessage.className = "profile-message" + (type ? " " + type : "");
  }

  function renderGroupAvatar(group) {
    groupAvatarPreview.innerHTML = "";
    if (group && group.avatar_url) {
      var img = document.createElement("img");
      img.src = group.avatar_url;
      img.alt = group.name || "群头像";
      groupAvatarPreview.appendChild(img);
      return;
    }
    groupAvatarPreview.textContent = ((group && group.name) || "群").trim().charAt(0) || "群";
  }

  function canManageGroup(group) {
    return !!(group && window.ChatApp.currentUser && group.owner_id === window.ChatApp.currentUser.id && group.status === 1);
  }

  function applyGroupFormMode(group) {
    var editable = !group || canManageGroup(group);
    groupName.readOnly = !editable;
    groupNotice.readOnly = !editable;
    saveGroupBtn.hidden = !editable;
    groupAvatarFile.disabled = !editable;
    if (groupAvatarUploadLabel) {
      groupAvatarUploadLabel.hidden = !editable;
    }
    if (groupInviteBlock) {
      groupInviteBlock.hidden = !editable;
    }
    dismissGroupBtn.hidden = !(group && canManageGroup(group));
  }

  function fillGroupForm(group) {
    editingGroup = group || null;
    currentGroupMemberIDs = {};
    groupTitle.textContent = editingGroup ? "群资料" : "创建群聊";
    groupName.value = editingGroup ? editingGroup.name || "" : "";
    groupNo.value = editingGroup ? editingGroup.group_no || "" : "创建后自动生成";
    groupNotice.value = editingGroup ? editingGroup.notice || "" : "";
    saveGroupBtn.textContent = editingGroup ? "保存群资料" : "创建群聊";
    groupMembersBlock.hidden = !editingGroup;
    renderGroupAvatar(editingGroup || { name: "群" });
    applyGroupFormMode(editingGroup);
  }

  function selectedFriendIDs() {
    return Array.prototype.slice.call(groupFriendList.querySelectorAll("input[type=checkbox]:checked")).filter(function (input) {
      return !input.disabled;
    }).map(function (input) {
      return Number(input.value);
    }).filter(Boolean);
  }

  function loadFriendChoices() {
    groupFriendList.innerHTML = '<p class="empty-list">正在加载好友...</p>';
    return ChatAPI.request("/api/friends").then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "好友列表加载失败");
      }
      var friends = result.data.list || [];
      if (friends.length === 0) {
        groupFriendList.innerHTML = '<p class="empty-list">暂无好友可邀请。</p>';
        return;
      }
      groupFriendList.innerHTML = "";
      friends.forEach(function (friend) {
        var isMember = !!currentGroupMemberIDs[friend.id];
        var label = document.createElement("label");
        label.className = "friend-item selectable-item" + (isMember ? " disabled" : "");
        label.innerHTML = window.ChatApp.avatarHTML(friend, "pill-avatar") +
          '<div class="friend-name"><strong>' + window.ChatApp.escapeHTML(friend.nickname || friend.username || "好友") +
          '</strong><span>@' + window.ChatApp.escapeHTML(friend.username || "") + (isMember ? ' · 已在群聊' : '') + '</span></div>' +
          '<input type="checkbox" value="' + friend.id + '"' + (isMember ? ' checked disabled aria-label="已在群聊"' : '') + '>';
        groupFriendList.appendChild(label);
      });
    }).catch(function (error) {
      groupFriendList.innerHTML = '<p class="empty-list">' + window.ChatApp.escapeHTML(error.message || "好友列表加载失败") + '</p>';
    });
  }

  function loadGroupMembers(groupID) {
    if (!groupID) {
      return Promise.resolve();
    }
    groupMembersBlock.hidden = false;
    groupMemberList.innerHTML = '<p class="empty-list">正在加载成员...</p>';
    return ChatAPI.request("/api/groups/" + groupID + "/members").then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "成员加载失败");
      }
      var members = result.data.list || [];
      currentGroupMemberIDs = {};
      members.forEach(function (member) {
        currentGroupMemberIDs[member.user_id || member.id] = true;
      });
      if (members.length === 0) {
        groupMemberList.innerHTML = '<p class="empty-list">暂无成员。</p>';
        return;
      }
      groupMemberList.innerHTML = "";
      members.forEach(function (member) {
        var role = member.role === 1 ? "群主" : member.role === 2 ? "管理员" : "成员";
        var memberID = Number(member.user_id || member.id || 0);
        var canRemove = canManageGroup(editingGroup) && memberID !== (window.ChatApp.currentUser && window.ChatApp.currentUser.id) && member.role !== 1;
        var memberName = member.nickname || member.username || "成员";
        var item = document.createElement("div");
        item.className = "friend-item group-member-item";
        item.innerHTML = window.ChatApp.avatarHTML(member, "pill-avatar") +
          '<div class="friend-name"><strong>' + window.ChatApp.escapeHTML(memberName) +
          '</strong><span>' + window.ChatApp.escapeHTML(role) + '</span></div>' +
          (canRemove ? '<button class="mini-button danger" type="button" data-remove-group-member="' + memberID +
          '" data-member-name="' + window.ChatApp.escapeHTML(memberName) + '">移出</button>' : '');
        groupMemberList.appendChild(item);
      });
    }).catch(function (error) {
      groupMemberList.innerHTML = '<p class="empty-list">' + window.ChatApp.escapeHTML(error.message || "成员加载失败") + '</p>';
    });
  }

  function openGroupModal(group) {
    pendingGroupAvatarFile = null;
    setGroupMessage("");
    fillGroupForm(group || null);
    groupMemberList.innerHTML = "";
    groupModal.hidden = false;
    if (!editingGroup) {
      loadFriendChoices();
      return;
    }
    setGroupMessage("正在加载群资料...");
    ChatAPI.request("/api/groups/" + editingGroup.id).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "群资料加载失败");
      }
      fillGroupForm(result.data || editingGroup);
      setGroupMessage("");
      if (canManageGroup(editingGroup)) {
        loadGroupMembers(editingGroup.id).then(loadFriendChoices);
        return;
      }
      loadGroupMembers(editingGroup.id);
    }).catch(function (error) {
      setGroupMessage(error.message || "群资料加载失败。", "error");
      loadGroupMembers(editingGroup.id);
    });
  }

  function closeGroupModal() {
    groupModal.hidden = true;
  }

  createGroupBtn.addEventListener("click", function () {
    openGroupModal(null);
  });

  closeGroupBtn.addEventListener("click", closeGroupModal);
  groupModal.addEventListener("click", function (event) {
    if (event.target === groupModal) {
      closeGroupModal();
    }
  });
  reloadGroupFriendsBtn.addEventListener("click", function () {
    loadFriendChoices();
  });

  groupMemberList.addEventListener("click", function (event) {
    var target = event.target.closest("[data-remove-group-member]");
    if (!target || !editingGroup) {
      return;
    }
    var userID = Number(target.getAttribute("data-remove-group-member"));
    var memberName = target.getAttribute("data-member-name") || "该成员";
    if (!userID || !window.confirm("确定将 " + memberName + " 移出群聊吗？")) {
      return;
    }
    window.ChatApp.setBusy(target, true, "正在移出");
    ChatAPI.del("/api/groups/" + editingGroup.id + "/members/" + userID).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "移出成员失败");
      }
      setGroupMessage("成员已移出群聊。", "success");
      return loadGroupMembers(editingGroup.id).then(loadFriendChoices);
    }).then(function () {
      loadConversations();
    }).catch(function (error) {
      setGroupMessage(error.message || "移出成员失败。", "error");
    }).finally(function () {
      window.ChatApp.setBusy(target, false);
    });
  });

  groupAvatarFile.addEventListener("change", function () {
    var file = groupAvatarFile.files && groupAvatarFile.files[0];
    if (!file) {
      return;
    }
    if (!/^image\/(png|jpeg|webp)$/.test(file.type)) {
      groupAvatarFile.value = "";
      setGroupMessage("群头像只能选择 PNG、JPG 或 WebP 图片。", "error");
      return;
    }
    if (file.size > 2 * 1024 * 1024) {
      groupAvatarFile.value = "";
      setGroupMessage("群头像原图不能超过 2 MB。", "error");
      return;
    }
    if (!editingGroup) {
      pendingGroupAvatarFile = file;
      groupAvatarPreview.innerHTML = '<img src="' + window.ChatApp.escapeHTML(URL.createObjectURL(file)) + '" alt="群头像预览">';
      setGroupMessage("群头像将在创建群后上传。", "success");
      return;
    }
    setGroupMessage("正在上传群头像...");
    ChatAPI.upload("/api/groups/" + editingGroup.id + "/avatar", "avatar", file).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "群头像上传失败");
      }
      editingGroup = result.data || editingGroup;
      renderGroupAvatar(editingGroup);
      setGroupMessage("群头像已更新。", "success");
      loadConversations();
    }).catch(function (error) {
      setGroupMessage(error.message || "群头像上传失败。", "error");
    }).finally(function () {
      groupAvatarFile.value = "";
    });
  });

  groupForm.addEventListener("submit", function (event) {
    event.preventDefault();
    var name = groupName.value.trim();
    var notice = groupNotice.value.trim();
    var ids = selectedFriendIDs();
    if (!name) {
      setGroupMessage("请输入群名。", "error");
      return;
    }
    window.ChatApp.setBusy(saveGroupBtn, true, "正在保存");
    var action;
    if (editingGroup) {
      action = ChatAPI.put("/api/groups/" + editingGroup.id, {
        name: name,
        avatar_url: editingGroup.avatar_url || "",
        notice: notice
      }).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "群资料保存失败");
        }
        editingGroup = result.data || editingGroup;
        if (ids.length > 0) {
          return ChatAPI.post("/api/groups/" + editingGroup.id + "/members", { user_ids: ids });
        }
        return result;
      });
    } else {
      action = ChatAPI.post("/api/groups", {
        name: name,
        notice: notice,
        member_ids: ids
      }).then(function (result) {
        if (!result || result.code !== 0) {
          throw new Error(result && result.message ? result.message : "创建群失败");
        }
        editingGroup = result.data;
        if (pendingGroupAvatarFile) {
          return ChatAPI.upload("/api/groups/" + editingGroup.id + "/avatar", "avatar", pendingGroupAvatarFile);
        }
        return result;
      });
    }
    action.then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "保存失败");
      }
      editingGroup = result.data && result.data.id ? result.data : editingGroup;
      setGroupMessage(editingGroup && editingGroup.status === 2 ? "群聊已解散。" : "群聊已保存。", "success");
      loadConversations().then(function (conversations) {
        var selected = conversations.find(function (item) {
          return item.type === 2 && item.group && editingGroup && item.group.id === editingGroup.id;
        });
        if (selected) {
          loadMessages(selected);
        }
      });
      if (editingGroup) {
        groupNo.value = editingGroup.group_no || groupNo.value;
        renderGroupAvatar(editingGroup);
        loadGroupMembers(editingGroup.id).then(function () {
          if (canManageGroup(editingGroup)) {
            loadFriendChoices();
          }
        });
      }
    }).catch(function (error) {
      setGroupMessage(error.message || "保存失败。", "error");
    }).finally(function () {
      window.ChatApp.setBusy(saveGroupBtn, false);
      pendingGroupAvatarFile = null;
      groupAvatarFile.value = "";
    });
  });

  dismissGroupBtn.addEventListener("click", function () {
    if (!editingGroup || !window.confirm("确定解散这个群聊吗？")) {
      return;
    }
    window.ChatApp.setBusy(dismissGroupBtn, true, "正在解散");
    ChatAPI.post("/api/groups/" + editingGroup.id + "/dismiss", {}).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "解散失败");
      }
      setGroupMessage("群聊已解散。", "success");
      dismissGroupBtn.hidden = true;
      loadConversations();
    }).catch(function (error) {
      setGroupMessage(error.message || "解散失败。", "error");
    }).finally(function () {
      window.ChatApp.setBusy(dismissGroupBtn, false);
    });
  });

  messageForm.addEventListener("submit", function (event) {
    event.preventDefault();
    if (!activeConversation) {
      setChatMessage("请先选择会话。", "error");
      return;
    }
    var content = messageInput.value.trim();
    if (!content) {
      setChatMessage("请输入消息内容。", "error");
      return;
    }
    ChatAPI.post("/api/conversations/" + activeConversation.id + "/messages", {
      content: content
    }).then(function (result) {
      if (!result || result.code !== 0) {
        throw new Error(result && result.message ? result.message : "发送失败");
      }
      messageInput.value = "";
      appendMessage(result.data);
      setChatMessage("");
      loadConversations();
    }).catch(function (error) {
      setChatMessage(error.message || "发送失败。", "error");
    });
  });

  function fileType(file) {
    if (file.type.indexOf("image/") === 0) {
      return "image";
    }
    if (file.type.indexOf("video/") === 0) {
      return "video";
    }
    return "file";
  }

  function messageType(type) {
    if (type === "image") {
      return 2;
    }
    if (type === "video") {
      return 3;
    }
    return 4;
  }

  function uploadAndSend(file) {
    if (!activeConversation) {
      setChatMessage("请先选择会话再发送文件。", "error");
      return Promise.resolve();
    }
    var type = fileType(file);
    setChatMessage("正在上传：" + file.name);
    return ChatAPI.upload("/api/files/upload", "file", file, {
      file_type: type,
      conversation_id: activeConversation.id
    }).then(function (uploadResult) {
      if (!uploadResult || uploadResult.code !== 0) {
        throw new Error(uploadResult && uploadResult.message ? uploadResult.message : "文件上传失败");
      }
      return ChatAPI.post("/api/conversations/" + activeConversation.id + "/messages", {
        message_type: messageType(type),
        file_id: uploadResult.data.file_id
      });
    }).then(function (messageResult) {
      if (!messageResult || messageResult.code !== 0) {
        throw new Error(messageResult && messageResult.message ? messageResult.message : "文件消息发送失败");
      }
      appendMessage(messageResult.data);
      setChatMessage("文件已发送。", "success");
      loadConversations();
    }).catch(function (error) {
      setChatMessage(error.message || "文件发送失败。", "error");
    });
  }

  function sendFiles(files) {
    var list = Array.prototype.slice.call(files || []);
    return list.reduce(function (chain, file) {
      return chain.then(function () {
        return uploadAndSend(file);
      });
    }, Promise.resolve());
  }

  function bindFileInput(input) {
    input.addEventListener("change", function () {
      sendFiles(input.files).finally(function () {
        input.value = "";
      });
    });
  }

  bindFileInput(imageInput);
  bindFileInput(videoInput);
  bindFileInput(fileInput);

  ["dragenter", "dragover"].forEach(function (name) {
    chatPanel.addEventListener(name, function (event) {
      event.preventDefault();
      if (dropHint) {
        dropHint.hidden = false;
      }
    });
  });

  ["dragleave", "drop"].forEach(function (name) {
    chatPanel.addEventListener(name, function (event) {
      event.preventDefault();
      if (dropHint) {
        dropHint.hidden = true;
      }
    });
  });

  chatPanel.addEventListener("drop", function (event) {
    var files = event.dataTransfer && event.dataTransfer.files;
    if (files && files.length > 0) {
      sendFiles(files);
    }
  });

  window.ChatApp.loadMe().then(function () {
    connectWebSocket();
    loadConversations().then(function (conversations) {
      if (friendID) {
        openPrivateConversation(friendID);
        return;
      }
      if (conversationID) {
        var selected = conversations.find(function (item) {
          return item.id === Number(conversationID);
        });
        if (selected) {
          loadMessages(selected);
        }
      }
    });
  });
})();
