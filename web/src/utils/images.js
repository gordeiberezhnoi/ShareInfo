import defaultAvatar from '@/assets/images/placeholders/avatar-default.svg'

/**
 * @param {string|null} photoLink 
 * @returns {string} 
 */
export function getUserAvatar(photoLink) {
  if (!photoLink) {
    return defaultAvatar
  }
  
  if (photoLink.startsWith('uploads/')) {
    return `/${photoLink}`
  }
  
  return photoLink
}

/**
 * @param {string|null} filePath 
 * @returns {string|null} 
 */
export function getUploadUrl(filePath) {
  if (!filePath) {
    return null
  }

  if (filePath.startsWith('http://') || filePath.startsWith('https://')) {
    return filePath
  }

  if (filePath.startsWith('uploads/')) {
    return `/${filePath}`
  }

  return `/uploads/${filePath}`
}

/**
 * @param {string} filename 
 * @returns {string} 
 */
export function getFileType(filename) {
  if (!filename) return 'file'
  
  const ext = filename.split('.').pop().toLowerCase()
  
  const imageExts = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg']
  const docExts = ['pdf', 'doc', 'docx', 'txt']
  const tableExts = ['xls', 'xlsx', 'csv']
  const presentationExts = ['ppt', 'pptx']
  const archiveExts = ['zip', 'rar', '7z', 'tar', 'gz']
  
  if (imageExts.includes(ext)) return 'image'
  if (docExts.includes(ext)) return 'document'
  if (tableExts.includes(ext)) return 'spreadsheet'
  if (presentationExts.includes(ext)) return 'presentation'
  if (archiveExts.includes(ext)) return 'archive'
  
  return 'file'
}

/**
 * @param {string} filename 
 * @returns {boolean}
 */
export function isImageFile(filename) {
  return getFileType(filename) === 'image'
}

/**
 * @param {string} filename 
 * @returns {string} 
 */
export function getFileIcon(filename) {
  const type = getFileType(filename)
  
  const icons = {
    image: '🖼️',
    document: '📄',
    spreadsheet: '📊',
    presentation: '📽️',
    archive: '📦',
    file: '📎'
  }
  
  return icons[type] || icons.file
}

/**
 * @param {string} filePath 
 * @returns {string}
 */
export function getFileName(filePath) {
  if (!filePath) return ''
  
  const path = filePath.replace(/^uploads\//, '')
  
  
  const parts = path.split('_')
  if (parts.length >= 3) {
    return parts.slice(2).join('_')
  }
  
  return path.split('/').pop()
}

/**
 * @param {number} bytes 
 * @returns {string} 
 */
export function formatFileSize(bytes) {
  if (bytes === 0) return '0 Bytes'
  
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}
