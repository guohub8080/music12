import { FactoryError } from "@common/processError/errorTypes"
import { getNote } from "./getNote"
import { Scale } from "@scale"
import type { T_ScaleModeInput } from "@scale-mode/static/types"

/**
 * 快捷创建 Scale 实例（音名 + 变音 + 45 结构 ID / 63 档案 ID / 上下行便利别名）
 */
export const getScale = (
  step: string,
  alter: number,
  modeOrProfileId: T_ScaleModeInput | string,
): Scale => {
  try {
    const rootNote = getNote(step, alter)
    return new Scale(
      rootNote.pianoKeyId,
      modeOrProfileId.trim().toUpperCase() as T_ScaleModeInput,
    )
  } catch (e) {
    throw new FactoryError((e as Error).message)
  }
}
