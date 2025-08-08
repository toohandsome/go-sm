// WebWorker for handling WebSocket heartbeat
let heartbeatInterval = null;
let intervalTime = 20000; // 默认5秒间隔

self.onmessage = function(e) {
  const { type, data } = e.data;
  
  switch(type) {
    case 'start':
      if (data && data.interval) {
        intervalTime = data.interval;
      }
      startHeartbeat();
      break;
      
    case 'stop':
      stopHeartbeat();
      break;
      
    case 'updateInterval':
      if (data && data.interval) {
        intervalTime = data.interval;
        // 重启心跳以应用新间隔
        stopHeartbeat();
        startHeartbeat();
      }
      break;
  }
};

function startHeartbeat() {
  if (heartbeatInterval) {
    clearInterval(heartbeatInterval);
  }
  
  heartbeatInterval = setInterval(() => {
    // 发送心跳信号给主线程
    self.postMessage({
      type: 'heartbeat',
      timestamp: Date.now()
    });
  }, intervalTime);
  
  // 通知主线程心跳已启动
  self.postMessage({
    type: 'started',
    interval: intervalTime
  });
}

function stopHeartbeat() {
  if (heartbeatInterval) {
    clearInterval(heartbeatInterval);
    heartbeatInterval = null;
  }
  
  // 通知主线程心跳已停止
  self.postMessage({
    type: 'stopped'
  });
}