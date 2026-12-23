<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Project, type EventInfo } from "./mygo";
import BlockWorkspace from "./components/BlockWorkspace.vue";

const events = ref<EventInfo[]>([]);
const currentId = ref<number | null>(null);

async function refresh() {
  events.value = await Project.listEvents();
}

onMounted(async () => {
  try {
    await refresh();
  } catch (err) {
    ElMessage.error(`加载事件列表失败: ${String(err)}`);
    return;
  }
  currentId.value = events.value[0]?.id ?? null;
});

async function addEvent() {
  const input = await ElMessageBox.prompt("事件名", "新建事件", {
    inputValue: `事件 ${events.value.length + 1}`,
  }).catch(() => null);
  if (!input?.value) return;
  const info = await Project.addEvent(input.value, "");
  await refresh();
  currentId.value = info.id;
}

async function removeEvent(ev: EventInfo) {
  const ok = await ElMessageBox.confirm(`删除事件「${ev.name}」？`, "删除事件", {
    type: "warning",
  }).catch(() => false);
  if (!ok) return;
  if (currentId.value === ev.id) currentId.value = null;
  await Project.deleteEvent(ev.id);
  await refresh();
  currentId.value ??= events.value[0]?.id ?? null;
}
</script>

<template>
  <div class="flex h-full text-sm">
    <aside
      class="flex w-60 shrink-0 flex-col border-r border-neutral-200 bg-neutral-50 dark:border-neutral-800 dark:bg-neutral-900"
    >
      <header class="px-4 py-3 text-base font-semibold">rpgo 编辑器</header>
      <div class="px-3 pb-2">
        <el-button size="small" type="primary" @click="addEvent">新建事件</el-button>
      </div>
      <nav class="flex-1 overflow-y-auto px-2">
        <div class="px-2 py-1 text-xs text-neutral-500">事件</div>
        <div
          v-for="ev in events"
          :key="ev.id"
          class="group flex cursor-pointer items-center justify-between rounded-md px-2 py-1.5"
          :class="
            ev.id === currentId
              ? 'bg-blue-600/10 text-blue-600 dark:text-blue-400'
              : 'hover:bg-neutral-200/60 dark:hover:bg-neutral-800'
          "
          @click="currentId = ev.id"
        >
          <span class="truncate">{{ ev.name }}</span>
          <button
            class="hidden text-xs text-neutral-400 hover:text-red-500 group-hover:block"
            @click.stop="removeEvent(ev)"
          >
            删除
          </button>
        </div>
      </nav>
    </aside>

    <main class="min-w-0 flex-1">
      <BlockWorkspace v-if="currentId !== null" :event-id="currentId" />
      <div v-else class="flex h-full items-center justify-center text-neutral-400">
        还没有事件，点左侧「新建事件」开始
      </div>
    </main>
  </div>
</template>
