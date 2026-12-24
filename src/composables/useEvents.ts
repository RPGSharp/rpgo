import { computed, readonly, ref, shallowRef } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Project, type EventInfo } from "../mygo";

/**
 * 事件列表的拥有者：数据加载、选中项、增删改都在这里，
 * 各面板（树/标签页/属性页）只是它的视图。
 */
export function useEvents() {
  const events = ref<EventInfo[]>([]);
  const selectedId = shallowRef<number | null>(null);
  const selected = computed(
    () => events.value.find((ev) => ev.id === selectedId.value) ?? null,
  );

  function select(id: number | null) {
    selectedId.value = id;
  }

  async function refresh() {
    events.value = await Project.listEvents();
    // 当前选中项可能已被删除/不存在，落到列表第一个。
    if (
      selectedId.value === null ||
      !events.value.some((ev) => ev.id === selectedId.value)
    ) {
      selectedId.value = events.value[0]?.id ?? null;
    }
  }

  async function load() {
    try {
      await refresh();
    } catch (err) {
      ElMessage.error(`加载事件列表失败: ${String(err)}`);
    }
  }

  async function add() {
    const input = await ElMessageBox.prompt("事件名", "新建事件", {
      inputValue: `事件 ${events.value.length + 1}`,
    }).catch(() => null);
    if (!input?.value) return;
    try {
      const info = await Project.addEvent(input.value, "");
      await refresh();
      select(info.id);
    } catch (err) {
      ElMessage.error(`新建事件失败: ${String(err)}`);
    }
  }

  async function remove(ev: EventInfo) {
    const ok = await ElMessageBox.confirm(
      `删除事件「${ev.name}」？`,
      "删除事件",
      { type: "warning" },
    ).catch(() => false);
    if (!ok) return;
    try {
      await Project.deleteEvent(ev.id);
      await refresh();
    } catch (err) {
      ElMessage.error(`删除事件失败: ${String(err)}`);
    }
  }

  async function rename(id: number, name: string) {
    const trimmed = name.trim();
    if (!trimmed) return;
    try {
      await Project.renameEvent(id, trimmed);
      await refresh();
    } catch (err) {
      ElMessage.error(`重命名失败: ${String(err)}`);
    }
  }

  return {
    events: readonly(events),
    selectedId: readonly(selectedId),
    selected,
    load,
    select,
    add,
    remove,
    rename,
  };
}
