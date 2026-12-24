<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import type { EventInfo } from "../mygo";

/**
 * 事件属性编辑模态框（原顶栏绿色框内容搬进来）：
 * 名字可改；事件页 / 触发 / 备注随数据模型落地逐步点亮。
 */
const props = defineProps<{ event: EventInfo | null }>();
const emit = defineEmits<{
  save: [id: number, name: string];
  close: [];
}>();

const visible = computed(() => props.event !== null);
const draftName = shallowRef("");
watch(
  () => props.event,
  (ev) => {
    draftName.value = ev?.name ?? "";
  },
);

const canSave = computed(
  () =>
    !!props.event &&
    draftName.value.trim() !== "" &&
    draftName.value.trim() !== props.event.name,
);

function save() {
  if (!props.event || !canSave.value) return;
  emit("save", props.event.id, draftName.value.trim());
}
</script>

<template>
  <el-dialog
    :model-value="visible"
    title="编辑事件"
    width="440px"
    append-to-body
    @close="emit('close')"
  >
    <el-form v-if="props.event" label-width="70px" size="small" @submit.prevent>
      <el-form-item label="名字">
        <el-input v-model="draftName" maxlength="40" />
      </el-form-item>
      <el-form-item label="ID">
        <span class="text-neutral-400">{{ props.event.id }}</span>
      </el-form-item>
      <el-form-item label="事件页">
        <el-radio-group size="small" model-value="1" disabled>
          <el-radio-button value="1">页1</el-radio-button>
        </el-radio-group>
        <el-button size="small" disabled class="ml-2">＋新页</el-button>
      </el-form-item>
      <el-form-item label="触发">
        <el-select size="small" model-value="action" class="!w-40" disabled>
          <el-option value="action" label="确定键" />
          <el-option value="touch" label="玩家接触" />
          <el-option value="parallel" label="并行处理" />
          <el-option value="autorun" label="自动执行" />
        </el-select>
      </el-form-item>
      <el-form-item label="备注">
        <el-input placeholder="开发中" disabled />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button size="small" @click="emit('close')">取消</el-button>
      <el-button size="small" type="primary" :disabled="!canSave" @click="save">
        确定
      </el-button>
    </template>
  </el-dialog>
</template>
