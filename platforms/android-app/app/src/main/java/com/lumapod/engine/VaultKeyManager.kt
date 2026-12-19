// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.engine

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Log
import java.io.File
import java.security.KeyStore
import java.security.SecureRandom
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Generates and persists a 32-byte AES master key for the Go credentials vault,
 * wrapped with an AndroidKeyStore AES-256-GCM key whenever the platform supports it.
 */
object VaultKeyManager {
    private const val TAG = "VaultKeyManager"
    private const val KEYSTORE_PROVIDER = "AndroidKeyStore"
    private const val KEY_ALIAS = "lumapod_vault_wrap_v1"
    private const val WRAPPED_FILE = "vault_key.enc"
    private const val FALLBACK_FILE = "vault_key.bin"
    private const val IV_LEN = 12
    private const val TAG_BITS = 128

    @Synchronized
    fun loadOrCreateHex(context: Context): String {
        val raw = loadOrCreateBytes(context)
        val hex = raw.joinToString("") { "%02x".format(it) }
        raw.fill(0)
        return hex
    }

    private fun loadOrCreateBytes(context: Context): ByteArray {
        val dir = context.noBackupFilesDir
        val wrappedFile = File(dir, WRAPPED_FILE)
        val fallbackFile = File(dir, FALLBACK_FILE)

        try {
            val wrapKey = getOrCreateKeystoreKey()
            if (wrappedFile.exists()) {
                val blob = wrappedFile.readBytes()
                if (blob.size > IV_LEN) {
                    val iv = blob.copyOfRange(0, IV_LEN)
                    val cipherText = blob.copyOfRange(IV_LEN, blob.size)
                    val cipher = Cipher.getInstance("AES/GCM/NoPadding")
                    cipher.init(Cipher.DECRYPT_MODE, wrapKey, GCMParameterSpec(TAG_BITS, iv))
                    val plain = cipher.doFinal(cipherText)
                    if (plain.size == 32) return plain
                }
            }
            val fresh = ByteArray(32).also { SecureRandom().nextBytes(it) }
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.ENCRYPT_MODE, wrapKey)
            val encrypted = cipher.doFinal(fresh)
            val out = ByteArray(cipher.iv.size + encrypted.size)
            System.arraycopy(cipher.iv, 0, out, 0, cipher.iv.size)
            System.arraycopy(encrypted, 0, out, cipher.iv.size, encrypted.size)
            writeAtomic(wrappedFile, out)
            return fresh
        } catch (t: Throwable) {
            Log.w(TAG, "AndroidKeyStore unavailable, falling back to private app storage", t)
        }

        if (fallbackFile.exists()) {
            val bytes = fallbackFile.readBytes()
            if (bytes.size == 32) return bytes
        }
        val fresh = ByteArray(32).also { SecureRandom().nextBytes(it) }
        writeAtomic(fallbackFile, fresh)
        return fresh
    }

    private fun getOrCreateKeystoreKey(): SecretKey {
        val ks = KeyStore.getInstance(KEYSTORE_PROVIDER).apply { load(null) }
        (ks.getKey(KEY_ALIAS, null) as? SecretKey)?.let { return it }

        val keyGen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, KEYSTORE_PROVIDER)
        val spec = KeyGenParameterSpec.Builder(
            KEY_ALIAS,
            KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT
        )
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(256)
            .build()
        keyGen.init(spec)
        return keyGen.generateKey()
    }

    private fun writeAtomic(target: File, data: ByteArray) {
        target.parentFile?.mkdirs()
        val tmp = File(target.parentFile, "${target.name}.tmp")
        tmp.writeBytes(data)
        tmp.setReadable(false, false)
        tmp.setReadable(true, true)
        tmp.setWritable(false, false)
        tmp.setWritable(true, true)
        if (!tmp.renameTo(target)) {
            target.writeBytes(data)
            tmp.delete()
        }
    }
}
