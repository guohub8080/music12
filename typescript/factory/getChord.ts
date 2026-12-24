import { FactoryError } from "@common/processError/errorTypes"
import type { T_SkeletonId } from "@chord-formula/static/deriveSkeleton"
import { isSkeletonId } from "@chord-formula/static/deriveSkeleton"
import { getNote } from "./getNote"
import { Chord } from "@chord"

/**
 * 快捷创建 Chord 实例（音名 + 变音 + 18 原子骨架 ID，对新建入口隐藏 97 预置词表）
 */
export const getChord = (
  step: string,
  alter: number,
  skeletonId: T_SkeletonId,
): Chord => {
  let rootPianoKeyId: number
  try {
    rootPianoKeyId = getNote(step, alter).pianoKeyId
  } catch (e) {
    throw new FactoryError((e as Error).message)
  }
  if (!isSkeletonId(skeletonId)) {
    // 委托 Chord 构造器抛出明确的 ChordError（spec/04 §7）
    return new Chord(rootPianoKeyId, skeletonId)
  }
  return new Chord(rootPianoKeyId, skeletonId)
}
