<template>
  <div class="monaco-editor-container">
    <div class="editor-toolbar">
      <span class="file-path">{{ filePath }}</span>
      <div class="toolbar-actions">
        <el-select 
          v-model="currentLanguage" 
          size="mini" 
          @change="changeLanguage"
          style="width: 120px; margin-right: 8px;"
          title="选择语言"
        >
          <el-option
            v-for="lang in supportedLanguages"
            :key="lang.value"
            :label="lang.label"
            :value="lang.value"
          >
          </el-option>
        </el-select>
        <el-button size="mini" @click="redetectLanguage" title="重新检测语言">
            <i class="el-icon-refresh"></i>
          </el-button>
          <el-button size="mini" @click="formatCode" title="格式化代码">
            <i class="el-icon-magic-stick"></i>
          </el-button>
          <el-button size="mini" @click="toggleWordWrap" title="切换自动换行">
            <i class="el-icon-sort"></i>
          </el-button>
          <el-button size="mini" @click="toggleTheme" title="切换主题">
            <i class="el-icon-moon" v-if="!isDark"></i>
            <i class="el-icon-sunny" v-else></i>
          </el-button>
          <el-button size="mini" @click="toggleFullscreen" title="全屏">
            <i class="el-icon-full-screen" v-if="!isFullscreen"></i>
            <i class="el-icon-aim" v-else></i>
          </el-button>
      </div>
    </div>
    <div ref="editorContainer" class="editor-container"></div>
  </div>
</template>

<script>
// 使用全局的monaco对象，通过CDN加载

export default {
  name: 'MonacoEditor',
  props: {
    value: {
      type: String,
      default: ''
    },
    language: {
      type: String,
      default: 'plaintext'
    },
    filePath: {
      type: String,
      default: ''
    },
    readOnly: {
      type: Boolean,
      default: false
    }
  },
  data() {
    return {
      editor: null,
      isDark: false,
      wordWrap: false,
      currentLanguage: '',
      isFullscreen: false,
      supportedLanguages: [
        { label: 'JavaScript', value: 'javascript' },
        { label: 'TypeScript', value: 'typescript' },
        { label: 'HTML', value: 'html' },
        { label: 'CSS', value: 'css' },
        { label: 'JSON', value: 'json' },
        { label: 'Python', value: 'python' },
        { label: 'Java', value: 'java' },
        { label: 'C++', value: 'cpp' },
        { label: 'C#', value: 'csharp' },
        { label: 'PHP', value: 'php' },
        { label: 'Go', value: 'go' },
        { label: 'Rust', value: 'rust' },
        { label: 'SQL', value: 'sql' },
        { label: 'Shell', value: 'shell' },
        { label: 'Markdown', value: 'markdown' },
        { label: 'XML', value: 'xml' },
        { label: 'YAML', value: 'yaml' },
        { label: 'Plain Text', value: 'plaintext' }
      ]
    }
  },
  mounted() {
    this.waitForMonaco()
  },
  beforeDestroy() {
    if (this.editor) {
      this.editor.dispose()
    }
  },
  watch: {
    value(newValue) {
      if (this.editor) {
        const currentValue = this.editor.getValue()
        if (currentValue !== newValue) {
          // 暂时移除事件监听，避免循环触发
          this.editor.setValue(newValue || '')
          // 确保光标位置正确
          this.editor.setPosition({ lineNumber: 1, column: 1 })
        }
      }
    },
    language(newLanguage) {
      if (this.editor) {
        window.monaco.editor.setModelLanguage(this.editor.getModel(), newLanguage)
        this.currentLanguage = newLanguage
      }
    },
    filePath(newFilePath) {
      // 当文件路径改变时，自动检测并更新语言类型
      if (this.editor && newFilePath) {
        const detectedLanguage = this.detectLanguage(newFilePath)
        // 总是根据文件路径自动检测语言，除非用户手动更改过语言
        window.monaco.editor.setModelLanguage(this.editor.getModel(), detectedLanguage)
        this.currentLanguage = detectedLanguage
        this.$emit('language-change', detectedLanguage)
        console.log('文件路径变化，自动检测语言：', newFilePath, '->', detectedLanguage)
      }
    }
  },
  methods: {
    waitForMonaco() {
      if (typeof window.monaco !== 'undefined') {
        this.initEditor()
      } else {
        setTimeout(() => {
          this.waitForMonaco()
        }, 100)
      }
    },
    
    initEditor() {
      // 检测文件语言
      const detectedLanguage = this.detectLanguage(this.filePath)
      this.currentLanguage = this.language || detectedLanguage
      
      // Monaco Editor 初始化
      console.log('开始初始化 Monaco Editor')
      
      this.editor = window.monaco.editor.create(this.$refs.editorContainer, {
        value: this.value || '',
        language: this.language || detectedLanguage,
        theme: this.isDark ? 'vs-dark' : 'vs',
        readOnly: this.readOnly,
        automaticLayout: true,
        fontSize: 14,
        fontFamily: 'Consolas, "Courier New", monospace',
        lineNumbers: 'on',
        minimap: { 
          enabled: true,
          showSlider: 'mouseover',
          renderCharacters: true,
          maxColumn: 120
        },
        scrollBeyondLastLine: false,
        wordWrap: this.wordWrap ? 'on' : 'off',
        tabSize: 2,
        insertSpaces: true,
        folding: true,
        foldingStrategy: 'indentation',
        showFoldingControls: 'always',
        lineDecorationsWidth: 10,
        lineNumbersMinChars: 3,
        glyphMargin: false,
        contextmenu: true,
        mouseWheelZoom: true,
        cursorBlinking: 'blink',
        cursorSmoothCaretAnimation: true,
        smoothScrolling: true,
        selectOnLineNumbers: true,
        roundedSelection: false,
        renderIndentGuides: true,
        renderWhitespace: 'selection',
        overviewRulerLanes: 3,
        hideCursorInOverviewRuler: true,
        // 增强语法高亮
        semanticHighlighting: {
          enabled: true
        },
        // 括号匹配
        matchBrackets: 'always',
        // 自动缩进
        autoIndent: 'full',
        // 智能选择
        smartSelect: {
          selectLeadingAndTrailingWhitespace: true
        },
        // 代码建议
        suggest: {
          showKeywords: true,
          showSnippets: true,
          showClasses: true,
          showFunctions: true,
          showVariables: true,
          showModules: true,
          showProperties: true,
          showValues: true,
          showMethods: true,
          showEvents: true,
          showOperators: true,
          showUnits: true,
          showColors: true,
          showFiles: true,
          showReferences: true,
          showFolders: true,
          showTypeParameters: true,
          showIssues: true,
          showUsers: true
        },
        // 快速建议
        quickSuggestions: {
          other: true,
          comments: false,
          strings: false
        },
        // 参数提示
        parameterHints: {
          enabled: true,
          cycle: true
        },
        // 悬停提示
        hover: {
          enabled: true,
          delay: 300,
          sticky: true
        },
        scrollbar: {
          vertical: 'visible',
          horizontal: 'visible',
          useShadows: false,
          verticalHasArrows: true,
          horizontalHasArrows: true,
          horizontalScrollbarSize: 12,
          verticalScrollbarSize: 12
        }
      })
      
      // 监听内容变化
      this.editor.onDidChangeModelContent(() => {
        this.$emit('input', this.editor.getValue())
        this.$emit('change', this.editor.getValue())
      })
      
      // 监听焦点事件
      this.editor.onDidFocusEditorText(() => {
        this.$emit('focus')
      })
      
      this.editor.onDidBlurEditorText(() => {
        this.$emit('blur')
      })
      
      console.log('Monaco Editor 初始化完成：', this.editor)
      // 通知父组件编辑器已初始化
      this.$emit('editor-ready', this.editor)
    },
    
    detectLanguage(filePath) {
      console.log('检测文件语言：', filePath)
      if (!filePath) return 'plaintext'
      
      const ext = filePath.toLowerCase().split('.').pop()
      const fileName = filePath.toLowerCase().split('/').pop().split('\\').pop()
      
      // 特殊文件名检测
      const specialFiles = {
        'dockerfile': 'dockerfile',
        'makefile': 'makefile',
        'rakefile': 'ruby',
        'gemfile': 'ruby',
        'vagrantfile': 'ruby',
        '.gitignore': 'ignore',
        '.dockerignore': 'ignore',
        '.env': 'dotenv',
        '.editorconfig': 'editorconfig'
      }
      
      if (specialFiles[fileName]) {
        return specialFiles[fileName]
      }
      
      const languageMap = {
        // JavaScript/TypeScript
        'js': 'javascript',
        'mjs': 'javascript',
        'cjs': 'javascript',
        'ts': 'typescript',
        'jsx': 'javascript',
        'tsx': 'typescript',
        
        // Web Technologies
        'vue': 'html',
        'html': 'html',
        'htm': 'html',
        'xhtml': 'html',
        'css': 'css',
        'scss': 'scss',
        'sass': 'sass',
        'less': 'less',
        'stylus': 'stylus',
        
        // Data formats
        'json': 'json',
        'jsonc': 'jsonc',
        'json5': 'json',
        'xml': 'xml',
        'yaml': 'yaml',
        'yml': 'yaml',
        'toml': 'toml',
        'ini': 'ini',
        'conf': 'ini',
        'cfg': 'ini',
        'properties': 'properties',
        
        // Documentation
        'md': 'markdown',
        'markdown': 'markdown',
        'mdown': 'markdown',
        'mkd': 'markdown',
        'rst': 'restructuredtext',
        'tex': 'latex',
        
        // Programming Languages
        'py': 'python',
        'pyw': 'python',
        'pyi': 'python',
        'go': 'go',
        'java': 'java',
        'kt': 'kotlin',
        'scala': 'scala',
        'c': 'c',
        'cpp': 'cpp',
        'cc': 'cpp',
        'cxx': 'cpp',
        'c++': 'cpp',
        'h': 'c',
        'hpp': 'cpp',
        'hxx': 'cpp',
        'cs': 'csharp',
        'fs': 'fsharp',
        'vb': 'vb',
        'php': 'php',
        'rb': 'ruby',
        'rbw': 'ruby',
        'pl': 'perl',
        'pm': 'perl',
        'r': 'r',
        'R': 'r',
        'swift': 'swift',
        'rs': 'rust',
        'dart': 'dart',
        'lua': 'lua',
        
        // Shell scripts
        'sh': 'shell',
        'bash': 'shell',
        'zsh': 'shell',
        'fish': 'shell',
        'ksh': 'shell',
        'csh': 'shell',
        'ps1': 'powershell',
        'psm1': 'powershell',
        'psd1': 'powershell',
        'bat': 'bat',
        'cmd': 'bat',
        
        // Database
        'sql': 'sql',
        'mysql': 'mysql',
        'pgsql': 'pgsql',
        
        // Other
        'dockerfile': 'dockerfile',
        'makefile': 'makefile',
        'mk': 'makefile',
        'cmake': 'cmake',
        'gradle': 'groovy',
        'groovy': 'groovy',
        'log': 'log',
        'txt': 'plaintext',
        'text': 'plaintext',
        'rtf': 'plaintext'
      }
      
      return languageMap[ext] || 'plaintext'
    },
    
    formatCode() {
      if (this.editor) {
        this.editor.getAction('editor.action.formatDocument').run()
      }
    },
    
    toggleWordWrap() {
      this.wordWrap = !this.wordWrap
      if (this.editor) {
        this.editor.updateOptions({ wordWrap: this.wordWrap ? 'on' : 'off' })
      }
    },
    
    toggleTheme() {
      this.isDark = !this.isDark
      if (this.editor) {
        window.monaco.editor.setTheme(this.isDark ? 'vs-dark' : 'vs')
      }
    },
    
    toggleFullscreen() {
      if(this.isFullscreen) {
        document.exitFullscreen();
      }else{
        document.getElementById("file-editor-content-full").requestFullscreen()
      }
      this.isFullscreen = !this.isFullscreen
      // this.$emit('fullscreen-toggle', this.isFullscreen)
      
      
      // 延迟调整编辑器大小，确保DOM更新完成
      this.$nextTick(() => {
        setTimeout(() => {
          if (this.editor) {
            this.editor.layout()
          }
        }, 100)
      })
    },
    
    getValue() {
      return this.editor ? this.editor.getValue() : ''
    },
    
    getEditor() {
      console.log('getEditor 被调用，当前 editor 状态：', this.editor)
      return this.editor
    },
    
    setValue(value) {
      if (this.editor) {
        this.editor.setValue(value || '')
        // 确保光标位置正确
        this.editor.setPosition({ lineNumber: 1, column: 1 })
        // 强制刷新编辑器
        this.editor.layout()
      }
    },
    
    focus() {
      if (this.editor) {
        this.editor.focus()
      }
    },
    
    resize() {
      if (this.editor) {
        this.editor.layout()
      }
    },
    
    changeLanguage(newLanguage) {
        if (this.editor) {
          window.monaco.editor.setModelLanguage(this.editor.getModel(), newLanguage)
          this.currentLanguage = newLanguage
          this.$emit('language-change', newLanguage)
        }
      },
      
      // 重新检测并应用语言类型
      redetectLanguage() {
        if (this.editor && this.filePath) {
          const detectedLanguage = this.detectLanguage(this.filePath)
          window.monaco.editor.setModelLanguage(this.editor.getModel(), detectedLanguage)
          this.currentLanguage = detectedLanguage
          this.$emit('language-change', detectedLanguage)
        }
      },
     
     // 设置语法高亮主题
     setHighlightTheme(theme) {
       if (this.editor) {
         window.monaco.editor.setTheme(theme)
       }
     },
     
     // 获取当前语言
     getCurrentLanguage() {
       if (this.editor) {
         return this.editor.getModel().getLanguageId()
       }
       return 'plaintext'
     },
     
     // 启用/禁用语法高亮
     toggleSyntaxHighlighting(enabled) {
       if (this.editor) {
         this.editor.updateOptions({
           semanticHighlighting: {
             enabled: enabled
           }
         })
       }
     }
  }
}
</script>

<style scoped>
.monaco-editor-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  overflow: hidden;
}

.editor-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background-color: #f5f7fa;
  border-bottom: 1px solid #e4e7ed;
  font-size: 14px;
}

.file-path {
  color: #606266;
  font-weight: 500;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
}

.editor-container {
  flex: 1;
  min-height: 400px;
}
</style>