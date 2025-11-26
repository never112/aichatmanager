<template>
  <div class="admin-users">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3>用户管理</h3>
          <el-button type="primary" @click="showAddUserDialog">新增用户</el-button>
        </div>
      </template>
      <el-table :data="users" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="phone" label="手机号" />
        <el-table-column prop="role" label="角色" width="100">
          <template #default="{ row }">
            <el-tag :type="row.role === 'admin' ? 'danger' : 'primary'">
              {{ row.role === 'admin' ? '管理员' : '用户' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'danger'">
              {{ row.status === 'active' ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="editUser(row)">
              编辑
            </el-button>
            <el-button
              :type="row.status === 'active' ? 'warning' : 'success'"
              size="small"
              @click="toggleUserStatus(row)"
            >
              {{ row.status === 'active' ? '禁用' : '启用' }}
            </el-button>
            <el-button type="danger" size="small" @click="deleteUser(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadUsers"
          @current-change="loadUsers"
        />
      </div>
    </el-card>

    <!-- 用户编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px">
      <el-form :model="userForm" label-width="100px">
        <el-form-item label="用户名">
          <el-input v-model="userForm.username" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="userForm.email" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="userForm.phone" />
        </el-form-item>
        <el-form-item label="密码" v-if="!userForm.id">
          <el-input v-model="userForm.password" type="password" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="userForm.role">
            <el-option label="用户" value="user" />
            <el-option label="管理员" value="admin" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveUser">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { ref, onMounted, computed } from 'vue'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { ElMessage } from 'element-plus'

export default {
  name: 'AdminUsers',
  setup() {
    const users = ref([])
    const dialogVisible = ref(false)
    const userForm = ref({
      id: null,
      username: '',
      email: '',
      phone: '',
      password: '',
      role: 'user'
    })
    const pagination = ref({
      page: 1,
      size: 20,
      total: 0
    })

    const dialogTitle = computed(() => {
      return userForm.value.id ? '编辑用户' : '新增用户'
    })

    const loadUsers = async () => {
      try {
        // TODO: 实现获取用户列表的API调用
        console.log('加载用户列表')
        users.value = [
          {
            id: 1,
            username: 'admin',
            email: 'admin@example.com',
            phone: '13800138000',
            role: 'admin',
            status: 'active',
            createdAt: new Date()
          }
        ]
        pagination.value.total = 1
      } catch (error) {
        console.error('加载用户列表失败:', error)
      }
    }

    const showAddUserDialog = () => {
      userForm.value = {
        id: null,
        username: '',
        email: '',
        phone: '',
        password: '',
        role: 'user'
      }
      dialogVisible.value = true
    }

    const editUser = (user) => {
      userForm.value = { ...user }
      dialogVisible.value = true
    }

    const saveUser = async () => {
      try {
        // TODO: 实现保存用户的API调用
        console.log('保存用户', userForm.value)
        dialogVisible.value = false
        loadUsers()
        ElMessage.success('保存成功')
      } catch (error) {
        console.error('保存用户失败:', error)
        ElMessage.error('保存失败')
      }
    }

    const toggleUserStatus = async (user) => {
      try {
        // TODO: 实现切换用户状态的API调用
        console.log('切换用户状态', user.id)
        user.status = user.status === 'active' ? 'disabled' : 'active'
        ElMessage.success('状态更新成功')
      } catch (error) {
        console.error('更新用户状态失败:', error)
        ElMessage.error('状态更新失败')
      }
    }

    const deleteUser = async (user) => {
      try {
        // TODO: 实现删除用户的API调用
        console.log('删除用户', user.id)
        loadUsers()
        ElMessage.success('删除成功')
      } catch (error) {
        console.error('删除用户失败:', error)
        ElMessage.error('删除失败')
      }
    }

    const formatDate = (date) => {
      return format(new Date(date), 'yyyy-MM-dd HH:mm:ss', { locale: zhCN })
    }

    onMounted(() => {
      loadUsers()
    })

    return {
      users,
      dialogVisible,
      userForm,
      pagination,
      dialogTitle,
      loadUsers,
      showAddUserDialog,
      editUser,
      saveUser,
      toggleUserStatus,
      deleteUser,
      formatDate
    }
  }
}
</script>

<style scoped>
.admin-users {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}
</style>