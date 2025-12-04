<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>聊天机器人管理</span>
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon>
            新建机器人
          </el-button>
        </div>
      </template>

      <!-- 搜索表单 -->
      <div class="search-form">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="机器人名称">
            <el-input v-model="searchForm.name" placeholder="请输入机器人名称" clearable />
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="searchForm.status" placeholder="请选择状态" clearable>
              <el-option label="启用" value="active" />
              <el-option label="禁用" value="inactive" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">搜索</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 表格 -->
      <el-table :data="chatbots" stripe>
        <el-table-column prop="name" label="机器人名称" />
        <el-table-column prop="description" label="描述" show-overflow-tooltip />
        <el-table-column prop="model" label="模型" width="120" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'danger'">
              {{ row.status === 'active' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button type="danger" size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 创建/编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="600px"
      @close="resetForm"
    >
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="100px"
      >
        <el-form-item label="机器人名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入机器人名称" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="form.description"
            type="textarea"
            :rows="3"
            placeholder="请输入机器人描述"
          />
        </el-form-item>
        <el-form-item label="模型" prop="model">
          <el-select v-model="form.model" placeholder="请选择模型">
            <el-option label="GPT-3.5" value="gpt-3.5-turbo" />
            <el-option label="GPT-4" value="gpt-4" />
            <el-option label="Claude" value="claude" />
          </el-select>
        </el-form-item>
        <el-form-item label="API密钥" prop="api_key">
          <el-input v-model="form.api_key" type="password" placeholder="请输入API密钥" show-password />
        </el-form-item>
        <el-form-item label="API地址" prop="api_url">
          <el-input v-model="form.api_url" placeholder="请输入API地址" />
        </el-form-item>
        <el-form-item label="系统提示词" prop="system_prompt">
          <el-input
            v-model="form.system_prompt"
            type="textarea"
            :rows="4"
            placeholder="请输入系统提示词"
          />
        </el-form-item>
        <el-form-item label="温度参数" prop="temperature">
          <el-slider v-model="form.temperature" :min="0" :max="2" :step="0.1" show-input />
        </el-form-item>
        <el-form-item label="最大Token" prop="max_tokens">
          <el-input-number v-model="form.max_tokens" :min="100" :max="8000" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio label="active">启用</el-radio>
            <el-radio label="inactive">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitLoading" @click="handleSubmit">
            确定
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue'
import { useStore } from 'vuex'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'

export default {
  name: 'ChatbotList',
  components: {
    Plus
  },
  setup() {
    const store = useStore()

    const chatbots = ref([])
    const dialogVisible = ref(false)
    const dialogTitle = ref('')
    const submitLoading = ref(false)
    const formRef = ref(null)

    const searchForm = reactive({
      name: '',
      status: ''
    })

    const pagination = reactive({
      page: 1,
      pageSize: 10,
      total: 0
    })

    const form = reactive({
      name: '',
      description: '',
      model: '',
      api_key: '',
      api_url: '',
      system_prompt: '',
      temperature: 0.7,
      max_tokens: 2000,
      status: 'active'
    })

    const rules = {
      name: [
        { required: true, message: '请输入机器人名称', trigger: 'blur' }
      ],
      model: [
        { required: true, message: '请选择模型', trigger: 'change' }
      ]
    }

    const loadChatbots = async () => {
      try {
        const params = {
          page: pagination.page,
          page_size: pagination.pageSize,
          ...searchForm
        }
        const response = await store.dispatch('chatbot/getChatbots', params)
        chatbots.value = response.data
        pagination.total = response.total
        console.log(chatbots.value)
        console.log(pagination.total)
      } catch (error) {
        ElMessage.error('获取机器人列表失败')
      }
    }

    const handleSearch = () => {
      pagination.page = 1
      loadChatbots()
    }

    const handleReset = () => {
      Object.assign(searchForm, {
        name: '',
        status: ''
      })
      handleSearch()
    }

    const handleSizeChange = (val) => {
      pagination.pageSize = val
      loadChatbots()
    }

    const handleCurrentChange = (val) => {
      pagination.page = val
      loadChatbots()
    }

    const showCreateDialog = () => {
      dialogTitle.value = '新建机器人'
      dialogVisible.value = true
      resetForm()
    }

    const handleEdit = (row) => {
      dialogTitle.value = '编辑机器人'
      dialogVisible.value = true
      Object.assign(form, row)
    }

    const handleDelete = async (row) => {
      try {
        await ElMessageBox.confirm('确定要删除这个机器人吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        await store.dispatch('chatbot/deleteChatbot', row.id)
        ElMessage.success('删除成功')
        loadChatbots()
      } catch (error) {
        if (error !== 'cancel') {
          ElMessage.error('删除失败')
        }
      }
    }

    const handleSubmit = async () => {
      if (!formRef.value) return

      try {
        await formRef.value.validate()
        submitLoading.value = true

        if (form.id) {
          await store.dispatch('chatbot/updateChatbot', { id: form.id, data: form })
          ElMessage.success('更新成功')
        } else {
          await store.dispatch('chatbot/createChatbot', form)
          ElMessage.success('创建成功')
        }

        dialogVisible.value = false
        loadChatbots()
      } catch (error) {
        ElMessage.error('操作失败')
      } finally {
        submitLoading.value = false
      }
    }

    const resetForm = () => {
      Object.assign(form, {
        name: '',
        description: '',
        model: '',
        api_key: '',
        api_url: '',
        system_prompt: '',
        temperature: 0.7,
        max_tokens: 2000,
        status: 'active'
      })
      if (formRef.value) {
        formRef.value.resetFields()
      }
    }

    onMounted(() => {
      loadChatbots()
    })

    return {
      chatbots,
      dialogVisible,
      dialogTitle,
      submitLoading,
      formRef,
      searchForm,
      pagination,
      form,
      rules,
      handleSearch,
      handleReset,
      handleSizeChange,
      handleCurrentChange,
      showCreateDialog,
      handleEdit,
      handleDelete,
      handleSubmit,
      resetForm
    }
  }
}
</script>