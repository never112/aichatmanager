<template>
  <div class="admin-config">
    <el-card>
      <template #header>
        <h3>系统配置</h3>
      </template>
      <el-tabs v-model="activeTab">
        <el-tab-pane label="基础设置" name="basic">
          <el-form :model="config.basic" label-width="120px">
            <el-form-item label="系统名称">
              <el-input v-model="config.basic.systemName" />
            </el-form-item>
            <el-form-item label="系统描述">
              <el-input v-model="config.basic.systemDescription" type="textarea" :rows="3" />
            </el-form-item>
            <el-form-item label="默认语言">
              <el-select v-model="config.basic.defaultLanguage">
                <el-option label="中文" value="zh-CN" />
                <el-option label="English" value="en-US" />
              </el-select>
            </el-form-item>
            <el-form-item label="系统时区">
              <el-select v-model="config.basic.timezone">
                <el-option label="Asia/Shanghai" value="Asia/Shanghai" />
                <el-option label="UTC" value="UTC" />
              </el-select>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="安全设置" name="security">
          <el-form :model="config.security" label-width="120px">
            <el-form-item label="登录验证码">
              <el-switch v-model="config.security.enableCaptcha" />
            </el-form-item>
            <el-form-item label="密码强度">
              <el-select v-model="config.security.passwordStrength">
                <el-option label="低" value="low" />
                <el-option label="中" value="medium" />
                <el-option label="高" value="high" />
              </el-select>
            </el-form-item>
            <el-form-item label="登录失败限制">
              <el-input-number v-model="config.security.maxLoginAttempts" :min="3" :max="10" />
              <span class="ml-2">次后锁定账号</span>
            </el-form-item>
            <el-form-item label="锁定时间">
              <el-input-number v-model="config.security.lockoutDuration" :min="5" :max="60" />
              <span class="ml-2">分钟</span>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="聊天设置" name="chat">
          <el-form :model="config.chat" label-width="120px">
            <el-form-item label="默认模型">
              <el-select v-model="config.chat.defaultModel">
                <el-option label="GPT-3.5" value="gpt-3.5-turbo" />
                <el-option label="GPT-4" value="gpt-4" />
                <el-option label="Claude" value="claude-3-sonnet" />
              </el-select>
            </el-form-item>
            <el-form-item label="最大消息长度">
              <el-input-number v-model="config.chat.maxMessageLength" :min="100" :max="10000" />
              <span class="ml-2">字符</span>
            </el-form-item>
            <el-form-item label="会话超时时间">
              <el-input-number v-model="config.chat.sessionTimeout" :min="10" :max="120" />
              <span class="ml-2">分钟</span>
            </el-form-item>
            <el-form-item label="启用文件上传">
              <el-switch v-model="config.chat.enableFileUpload" />
            </el-form-item>
            <el-form-item label="最大文件大小">
              <el-input-number v-model="config.chat.maxFileSize" :min="1" :max="100" />
              <span class="ml-2">MB</span>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="邮件设置" name="email">
          <el-form :model="config.email" label-width="120px">
            <el-form-item label="SMTP服务器">
              <el-input v-model="config.email.smtpHost" />
            </el-form-item>
            <el-form-item label="SMTP端口">
              <el-input-number v-model="config.email.smtpPort" :min="1" :max="65535" />
            </el-form-item>
            <el-form-item label="用户名">
              <el-input v-model="config.email.smtpUsername" />
            </el-form-item>
            <el-form-item label="密码">
              <el-input v-model="config.email.smtpPassword" type="password" show-password />
            </el-form-item>
            <el-form-item label="发件人">
              <el-input v-model="config.email.fromAddress" />
            </el-form-item>
            <el-form-item label="启用SSL">
              <el-switch v-model="config.email.enableSSL" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="testEmail">测试邮件</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>

      <div class="config-actions">
        <el-button type="primary" @click="saveConfig">保存配置</el-button>
        <el-button @click="resetConfig">重置配置</el-button>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'

export default {
  name: 'AdminConfig',
  setup() {
    const activeTab = ref('basic')
    const config = ref({
      basic: {
        systemName: 'AI聊天管理系统',
        systemDescription: '基于AI的智能聊天管理平台',
        defaultLanguage: 'zh-CN',
        timezone: 'Asia/Shanghai'
      },
      security: {
        enableCaptcha: true,
        passwordStrength: 'medium',
        maxLoginAttempts: 5,
        lockoutDuration: 30
      },
      chat: {
        defaultModel: 'gpt-3.5-turbo',
        maxMessageLength: 2000,
        sessionTimeout: 30,
        enableFileUpload: true,
        maxFileSize: 10
      },
      email: {
        smtpHost: '',
        smtpPort: 587,
        smtpUsername: '',
        smtpPassword: '',
        fromAddress: '',
        enableSSL: true
      }
    })

    const loadConfig = async () => {
      try {
        // TODO: 实现获取系统配置的API调用
        console.log('加载系统配置')
      } catch (error) {
        console.error('加载系统配置失败:', error)
      }
    }

    const saveConfig = async () => {
      try {
        // TODO: 实现保存系统配置的API调用
        console.log('保存系统配置', config.value)
        ElMessage.success('配置保存成功')
      } catch (error) {
        console.error('保存系统配置失败:', error)
        ElMessage.error('配置保存失败')
      }
    }

    const resetConfig = () => {
      // 重置为默认配置
      config.value = {
        basic: {
          systemName: 'AI聊天管理系统',
          systemDescription: '基于AI的智能聊天管理平台',
          defaultLanguage: 'zh-CN',
          timezone: 'Asia/Shanghai'
        },
        security: {
          enableCaptcha: true,
          passwordStrength: 'medium',
          maxLoginAttempts: 5,
          lockoutDuration: 30
        },
        chat: {
          defaultModel: 'gpt-3.5-turbo',
          maxMessageLength: 2000,
          sessionTimeout: 30,
          enableFileUpload: true,
          maxFileSize: 10
        },
        email: {
          smtpHost: '',
          smtpPort: 587,
          smtpUsername: '',
          smtpPassword: '',
          fromAddress: '',
          enableSSL: true
        }
      }
      ElMessage.success('配置已重置')
    }

    const testEmail = async () => {
      try {
        // TODO: 实现测试邮件发送的API调用
        console.log('测试邮件发送', config.value.email)
        ElMessage.success('测试邮件发送成功')
      } catch (error) {
        console.error('测试邮件发送失败:', error)
        ElMessage.error('测试邮件发送失败')
      }
    }

    onMounted(() => {
      loadConfig()
    })

    return {
      activeTab,
      config,
      saveConfig,
      resetConfig,
      testEmail
    }
  }
}
</script>

<style scoped>
.admin-config {
  padding: 20px;
}

.config-actions {
  margin-top: 20px;
  text-align: center;
}

.ml-2 {
  margin-left: 8px;
}
</style>