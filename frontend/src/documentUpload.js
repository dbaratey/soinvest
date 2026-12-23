export const MAX_DOCUMENT_FILE_BYTES = 15 * 1024 * 1024
export const MAX_DOCUMENT_BATCH_BYTES = 60 * 1024 * 1024

export function documentUploadError(files) {
  if (files.some((file) => file.size > MAX_DOCUMENT_FILE_BYTES)) {
    return 'Размер файла не должен превышать 15 МБ'
  }
  if (files.reduce((total, file) => total + file.size, 0) > MAX_DOCUMENT_BATCH_BYTES) {
    return 'Общий размер файлов не должен превышать 60 МБ'
  }
  return ''
}
