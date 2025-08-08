<template>
  <div class="text-diff-container">
    <div class="diff-header">
      <h2>文本对比工具</h2>
      <div class="diff-actions">
        <el-button type="primary" @click="compareTexts" icon="el-icon-refresh">对比文本</el-button>
        <el-button @click="clearTexts" icon="el-icon-delete">清空</el-button>
        <el-button @click="swapTexts" icon="el-icon-sort">交换</el-button>
      </div>
    </div>

    <div class="diff-content">
      <!-- 输入区域 -->
      <div class="input-section">
        <div class="input-panel">
          <div class="panel-header">
            <span class="panel-title">原始文本 (A)</span>
            <span class="line-count">{{ leftLineCount }} 行</span>
          </div>
          <div class="diff-textarea-container">
             <div class="diff-line-numbers" ref="leftLineNumbers">
               <div 
                 v-for="n in Math.max(leftLineCount, 1)" 
                 :key="'left-num-' + n"
                 class="line-number"
               >
                 {{ n }}
               </div>
             </div>
             <textarea
               ref="leftTextarea"
               v-model="leftText"
               placeholder="请输入原始文本..."
               class="diff-textarea"
               :class="{ 'has-diff': diffResult.length > 0 }"
               @input="onLeftTextChange"
               @scroll="syncScroll('left', $event)"
             ></textarea>
           </div>
        </div>

        <div class="input-panel">
          <div class="panel-header">
            <span class="panel-title">对比文本 (B)</span>
            <span class="line-count">{{ rightLineCount }} 行</span>
          </div>
          <div class="diff-textarea-container">
             <div class="diff-line-numbers" ref="rightLineNumbers">
               <div 
                 v-for="n in Math.max(rightLineCount, 1)" 
                 :key="'right-num-' + n"
                 class="line-number"
               >
                 {{ n }}
               </div>
             </div>
             <textarea
               ref="rightTextarea"
               v-model="rightText"
               placeholder="请输入对比文本..."
               class="diff-textarea"
               :class="{ 'has-diff': diffResult.length > 0 }"
               @input="onRightTextChange"
               @scroll="syncScroll('right', $event)"
             ></textarea>
           </div>
        </div>
      </div>

      <!-- 对比结果区域 -->
       <div class="diff-result" v-if="diffResult.length > 0">
         <div class="result-header">
           <h3>对比结果</h3>
           <div class="diff-stats">
             <span class="stat-item added">+{{ addedLines }} 新增</span>
             <span class="stat-item removed">-{{ removedLines }} 删除</span>
             <span class="stat-item modified">~{{ modifiedLines }} 修改</span>
           </div>
         </div>

         <div class="diff-display">
           <div class="diff-panel">
             <div class="panel-header">
               <span class="panel-title">原始文本 (A)</span>
             </div>
             <div class="diff-content-area" @scroll="syncDiffScroll('left', $event)" ref="leftDiffArea">
               <div 
                 v-for="(line, index) in leftDisplayLines" 
                 :key="'left-' + index"
                 :class="['diff-line', line.type]"
               >
                 <span class="line-number">{{ line.lineNumber }}</span>
                 <span class="line-content">{{ line.content }}</span>
               </div>
             </div>
           </div>

           <div class="diff-panel">
             <div class="panel-header">
               <span class="panel-title">对比文本 (B)</span>
             </div>
             <div class="diff-content-area" @scroll="syncDiffScroll('right', $event)" ref="rightDiffArea">
               <div 
                 v-for="(line, index) in rightDisplayLines" 
                 :key="'right-' + index"
                 :class="['diff-line', line.type]"
               >
                 <span class="line-number">{{ line.lineNumber }}</span>
                 <span class="line-content">{{ line.content }}</span>
               </div>
             </div>
           </div>
         </div>
       </div>

       <!-- 空状态 -->
       <div class="empty-state" v-else>
         <el-empty description="请输入文本并点击对比按钮查看差异"></el-empty>
       </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'TextDiff',
  data() {
    return {
      leftText: '',
      rightText: '',
      diffResult: [],
      leftDisplayLines: [],
      rightDisplayLines: [],
      addedLines: 0,
      removedLines: 0,
      modifiedLines: 0
    }
  },
  computed: {
    leftLineCount() {
      return this.leftText ? this.leftText.split('\n').length : 0
    },
    rightLineCount() {
      return this.rightText ? this.rightText.split('\n').length : 0
    }
  },
  mounted() {
    this.loadExample()

  },
  methods: {
    loadExample() {
      this.leftText = `function calculateSum(a, b) {
  return a + b;
}

function calculateProduct(a, b) {
  return a * b;
}

const result = calculateSum(5, 3);
console.log('Sum:', result);`
      
      this.rightText = `function calculateSum(a, b, c = 0) {
  return a + b + c;
}

function calculateProduct(a, b) {
  return a * b;
}

function calculateDivision(a, b) {
  if (b === 0) {
    throw new Error('Division by zero');
  }
  return a / b;
}

const result = calculateSum(5, 3, 2);
console.log('Sum with default:', result);`
      

    },
    
    onLeftTextChange() {
      // 清除对比结果，因为文本已改变
      if (this.diffResult.length > 0) {
        this.diffResult = []
        this.leftDisplayLines = []
        this.rightDisplayLines = []
        this.addedLines = 0
        this.removedLines = 0
        this.modifiedLines = 0
      }
    },
    
    onRightTextChange() {
      // 清除对比结果，因为文本已改变
      if (this.diffResult.length > 0) {
        this.diffResult = []
        this.leftDisplayLines = []
        this.rightDisplayLines = []
        this.addedLines = 0
        this.removedLines = 0
        this.modifiedLines = 0
      }
    },
    
    compareTexts() {
      if (!this.leftText.trim() && !this.rightText.trim()) {
        this.$message.warning('请输入要对比的文本')
        return
      }
      
      const leftLines = this.leftText.split('\n')
      const rightLines = this.rightText.split('\n')
      
      this.generateDiff(leftLines, rightLines)
    },
    
    generateDiff(leftLines, rightLines) {
      const diff = this.computeLCS(leftLines, rightLines)
      this.leftDisplayLines = []
      this.rightDisplayLines = []
      this.addedLines = 0
      this.removedLines = 0
      this.modifiedLines = 0
      
      let leftIndex = 0
      let rightIndex = 0
      let leftLineNum = 1
      let rightLineNum = 1
      
      for (const operation of diff) {
        if (operation.type === 'equal') {
          for (let i = 0; i < operation.count; i++) {
            this.leftDisplayLines.push({
              type: 'equal',
              content: leftLines[leftIndex + i] || '',
              lineNumber: leftLineNum++
            })
            this.rightDisplayLines.push({
              type: 'equal',
              content: rightLines[rightIndex + i] || '',
              lineNumber: rightLineNum++
            })
          }
          leftIndex += operation.count
          rightIndex += operation.count
        } else if (operation.type === 'delete') {
          for (let i = 0; i < operation.count; i++) {
            this.leftDisplayLines.push({
              type: 'removed',
              content: leftLines[leftIndex + i] || '',
              lineNumber: leftLineNum++
            })
            this.rightDisplayLines.push({
              type: 'empty',
              content: '',
              lineNumber: ''
            })
            this.removedLines++
          }
          leftIndex += operation.count
        } else if (operation.type === 'insert') {
          for (let i = 0; i < operation.count; i++) {
            this.leftDisplayLines.push({
              type: 'empty',
              content: '',
              lineNumber: ''
            })
            this.rightDisplayLines.push({
              type: 'added',
              content: rightLines[rightIndex + i] || '',
              lineNumber: rightLineNum++
            })
            this.addedLines++
          }
          rightIndex += operation.count
        }
      }
      
      this.diffResult = diff
      this.updateDisplayLines()
    },
    

    
    syncScroll(side, event) {
      const target = event.target
      const scrollTop = target.scrollTop
      
      // 同步行号滚动
      if (side === 'left') {
        this.$refs.leftLineNumbers.scrollTop = scrollTop
      } else {
        this.$refs.rightLineNumbers.scrollTop = scrollTop
      }
    },
    
    syncDiffScroll(side, event) {
      const scrollTop = event.target.scrollTop
      const lineHeight = 18 // 每行的高度
      
      // 计算当前滚动位置对应的行索引
      const currentLineIndex = Math.floor(scrollTop / lineHeight)
      
      if (side === 'left' && this.$refs.rightDiffArea) {
        // 找到左侧当前行对应的右侧行
        const targetRightIndex = this.findCorrespondingLine(currentLineIndex, 'left')
        if (targetRightIndex !== -1) {
          this.$refs.rightDiffArea.scrollTop = targetRightIndex * lineHeight
        }
      } else if (side === 'right' && this.$refs.leftDiffArea) {
        // 找到右侧当前行对应的左侧行
        const targetLeftIndex = this.findCorrespondingLine(currentLineIndex, 'right')
        if (targetLeftIndex !== -1) {
          this.$refs.leftDiffArea.scrollTop = targetLeftIndex * lineHeight
        }
      }
    },
    
    findCorrespondingLine(lineIndex, fromSide) {
      const sourceLines = fromSide === 'left' ? this.leftDisplayLines : this.rightDisplayLines
      const targetLines = fromSide === 'left' ? this.rightDisplayLines : this.leftDisplayLines
      
      if (lineIndex >= sourceLines.length) {
        return targetLines.length - 1
      }
      
      const sourceLine = sourceLines[lineIndex]
      
      // 如果是相同的行，直接找到对应位置
      if (sourceLine.type === 'equal') {
        // 找到目标侧相同内容的行
        for (let i = 0; i < targetLines.length; i++) {
          if (targetLines[i].type === 'equal' && 
              targetLines[i].content === sourceLine.content &&
              targetLines[i].lineNumber === sourceLine.lineNumber) {
            return i
          }
        }
      }
      
      // 如果是新增/删除行，找到最近的相同行作为参考
      let nearestEqualIndex = -1
      let minDistance = Infinity
      
      for (let i = 0; i < targetLines.length; i++) {
        if (targetLines[i].type === 'equal') {
          const distance = Math.abs(i - lineIndex)
          if (distance < minDistance) {
            minDistance = distance
            nearestEqualIndex = i
          }
        }
      }
      
      return nearestEqualIndex !== -1 ? nearestEqualIndex : Math.min(lineIndex, targetLines.length - 1)
    },
    
    computeLCS(left, right) {
      const m = left.length
      const n = right.length
      const dp = Array(m + 1).fill().map(() => Array(n + 1).fill(0))
      
      // 构建LCS表
      for (let i = 1; i <= m; i++) {
        for (let j = 1; j <= n; j++) {
          if (left[i - 1] === right[j - 1]) {
            dp[i][j] = dp[i - 1][j - 1] + 1
          } else {
            dp[i][j] = Math.max(dp[i - 1][j], dp[i][j - 1])
          }
        }
      }
      
      // 回溯生成差异操作序列
      const operations = []
      let i = m, j = n
      
      while (i > 0 || j > 0) {
        if (i > 0 && j > 0 && left[i - 1] === right[j - 1]) {
          // 相同行，向前查找连续相同的行
          let count = 0
          while (i > 0 && j > 0 && left[i - 1] === right[j - 1]) {
            count++
            i--
            j--
          }
          operations.unshift({ type: 'equal', count })
        } else if (i > 0 && (j === 0 || dp[i - 1][j] >= dp[i][j - 1])) {
          // 删除行
          let count = 0
          while (i > 0 && (j === 0 || dp[i - 1][j] >= dp[i][j - 1])) {
            count++
            i--
            if (j > 0 && dp[i][j] === dp[i][j - 1]) break
          }
          operations.unshift({ type: 'delete', count })
        } else {
          // 插入行
          let count = 0
          while (j > 0 && (i === 0 || dp[i][j - 1] > dp[i - 1][j])) {
            count++
            j--
            if (i > 0 && dp[i][j] === dp[i - 1][j]) break
          }
          operations.unshift({ type: 'insert', count })
        }
      }
      
      return operations
    },
    
    clearTexts() {
      this.leftText = ''
      this.rightText = ''
      this.diffResult = []
      this.leftDisplayLines = []
      this.rightDisplayLines = []
      this.addedLines = 0
      this.removedLines = 0
      this.modifiedLines = 0
    },
    
    swapTexts() {
      const temp = this.leftText
      this.leftText = this.rightText
      this.rightText = temp
      
      this.$nextTick(() => {
        if (this.diffResult.length > 0) {
          this.compareTexts()
        }
      })
    }
  }
}
</script>

<style scoped>
.text-diff-container {
  padding: 20px;
  background: #f5f5f5;
  min-height: 100vh;
}

.diff-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding: 15px 20px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.diff-header h2 {
  margin: 0;
  color: #333;
}

.diff-actions {
  display: flex;
  gap: 10px;
}

.diff-content {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  overflow: hidden;
}

.input-section {
  display: flex;
  border-bottom: 1px solid #e0e0e0;
}

.input-panel {
  flex: 1;
  border-right: 1px solid #e0e0e0;
}

.input-panel:last-child {
  border-right: none;
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background: #f8f9fa;
  border-bottom: 1px solid #e0e0e0;
  font-weight: 500;
}

.panel-title {
  color: #333;
  font-size: 14px;
}

.line-count {
  color: #666;
  font-size: 12px;
}

.diff-textarea-container {
  position: relative;
  height: 400px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: hidden;
  display: flex;
}

.diff-line-numbers {
  width: 50px;
  background: #f8f9fa;
  border-right: 1px solid #e0e0e0;
  overflow: hidden;
  flex-shrink: 0;
}

.diff-line-numbers .line-number {
    padding: 2px 8px;
    color: #666;
    text-align: right;
    font-family: 'Courier New', monospace;
    font-size: 13px;
    line-height: 1.5;
    min-height: 20px;
    user-select: none;
  }

  .diff-textarea {
    flex: 1;
    border: none;
    outline: none;
    resize: none;
    font-family: 'Courier New', monospace;
    font-size: 13px;
    line-height: 1.5;
    padding: 2px 8px;
    background: white;
    color: #333;
    overflow-y: auto;
  }
  
  .diff-textarea:focus {
    background: #fafafa;
  }

.diff-stats {
  display: flex;
  gap: 15px;
}

.stat-item {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.stat-item.added {
  background: #d4edda;
  color: #155724;
}

.stat-item.removed {
  background: #f8d7da;
  color: #721c24;
}

.stat-item.modified {
  background: #fff3cd;
  color: #856404;
}

/* 对比结果区域样式 */
.diff-result {
  margin-top: 20px;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  background: #fff;
  overflow: hidden;
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  background: #f5f7fa;
  border-bottom: 1px solid #e4e7ed;
}

.result-header h3 {
  margin: 0;
  font-size: 16px;
  color: #303133;
  font-weight: 600;
}

.diff-display {
  display: flex;
  height: 500px;
}

.diff-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #e4e7ed;
}

.diff-panel:last-child {
   border-right: none;
 }
 
 .panel-header {
   padding: 10px 15px;
   background: #fafafa;
   border-bottom: 1px solid #e4e7ed;
   font-weight: 600;
   color: #606266;
   font-size: 14px;
 }

.diff-content-area {
  flex: 1;
  overflow-y: auto;
  font-family: 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.4;
}

.diff-line {
  display: flex;
  min-height: 18px;
  border-bottom: 1px solid #f0f0f0;
}

.diff-line:hover {
  background-color: #f8f9fa;
}

.diff-line .line-number {
  width: 50px;
  padding: 2px 8px;
  background: #f5f5f5;
  border-right: 1px solid #e0e0e0;
  color: #999;
  text-align: right;
  font-size: 12px;
  user-select: none;
  flex-shrink: 0;
}

.diff-line .line-content {
  padding: 2px 8px;
  flex: 1;
  white-space: pre-wrap;
  word-break: break-all;
}

/* 差异类型样式 */
.diff-line.added {
  background-color: #e6ffed;
}

.diff-line.added .line-number {
  background-color: #acf2bd;
  color: #22863a;
}

.diff-line.removed {
  background-color: #ffeef0;
}

.diff-line.removed .line-number {
  background-color: #fdb8c0;
  color: #d73a49;
}

.diff-line.equal {
  background-color: #fff;
}

.diff-line.empty {
  background-color: #f8f9fa;
  color: #999;
}

.diff-line.empty .line-number {
  background-color: #e9ecef;
}

/* 空状态样式 */
.empty-state {
  margin-top: 20px;
  padding: 40px;
  text-align: center;
  background: #fafafa;
  border-radius: 6px;
  border: 1px dashed #d9d9d9;
}

/* 滚动条样式 */
.diff-textarea::-webkit-scrollbar,
.diff-line-numbers::-webkit-scrollbar,
.diff-content-area::-webkit-scrollbar {
  width: 8px;
}

.diff-textarea::-webkit-scrollbar-track,
.diff-line-numbers::-webkit-scrollbar-track,
.diff-content-area::-webkit-scrollbar-track {
  background: #f1f1f1;
}

.diff-textarea::-webkit-scrollbar-thumb,
.diff-line-numbers::-webkit-scrollbar-thumb,
.diff-content-area::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 4px;
}

.diff-textarea::-webkit-scrollbar-thumb:hover,
.diff-line-numbers::-webkit-scrollbar-thumb:hover,
.diff-content-area::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>