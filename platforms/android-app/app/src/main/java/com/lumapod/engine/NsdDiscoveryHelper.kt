// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.engine

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.util.Log
import org.json.JSONArray
import org.json.JSONObject
import java.net.Inet4Address
import java.nio.charset.StandardCharsets
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.Executors
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Supplements Go's multicast mDNS discovery with Android's native NsdManager
 * and holds a WifiManager.MulticastLock so AirPlay advertisements reach the app.
 */
class NsdDiscoveryHelper(
    private val context: Context,
    private val onRecordsUpdated: (JSONArray) -> Unit
) {
    companion object {
        private const val TAG = "NsdDiscoveryHelper"
        private val SERVICE_TYPES = listOf("_airplay._tcp.", "_raop._tcp.")
    }

    private data class RecordKey(val serviceType: String, val serviceName: String)

    private val nsdManager = context.getSystemService(Context.NSD_SERVICE) as? NsdManager
    private val wifiManager = context.applicationContext.getSystemService(Context.WIFI_SERVICE) as? WifiManager
    private val executor = Executors.newSingleThreadExecutor { r ->
        Thread(r, "lumapod-nsd").apply { isDaemon = true }
    }
    private val started = AtomicBoolean(false)
    private var multicastLock: WifiManager.MulticastLock? = null
    private val discoveryListeners = mutableListOf<NsdManager.DiscoveryListener>()
    private val infoCallbacksApi34 = ConcurrentHashMap<RecordKey, NsdManager.ServiceInfoCallback>()
    private val resolvedRecords = ConcurrentHashMap<RecordKey, JSONObject>()

    // Legacy API 29-33 serialized resolve queue
    private val legacyResolveQueue = LinkedBlockingQueue<NsdServiceInfo>()
    private val legacyResolving = AtomicBoolean(false)

    fun start() {
        if (!started.compareAndSet(false, true)) return
        acquireMulticastLock()
        val mgr = nsdManager ?: return
        for (serviceType in SERVICE_TYPES) {
            val listener = createDiscoveryListener(serviceType)
            try {
                mgr.discoverServices(serviceType, NsdManager.PROTOCOL_DNS_SD, listener)
                discoveryListeners.add(listener)
            } catch (t: Throwable) {
                Log.w(TAG, "Failed to start NSD discovery for $serviceType", t)
            }
        }
    }

    fun restart() {
        stop()
        start()
    }

    fun stop() {
        if (!started.compareAndSet(true, false)) return
        val mgr = nsdManager
        if (mgr != null) {
            for (listener in discoveryListeners) {
                try {
                    mgr.stopServiceDiscovery(listener)
                } catch (_: Throwable) {
                }
            }
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                for (cb in infoCallbacksApi34.values) {
                    try {
                        mgr.unregisterServiceInfoCallback(cb)
                    } catch (_: Throwable) {
                    }
                }
            }
        }
        discoveryListeners.clear()
        infoCallbacksApi34.clear()
        legacyResolveQueue.clear()
        legacyResolving.set(false)
        releaseMulticastLock()
    }

    private fun acquireMulticastLock() {
        try {
            val lock = wifiManager?.createMulticastLock("LumaPod-mDNS") ?: return
            lock.setReferenceCounted(false)
            lock.acquire()
            multicastLock = lock
        } catch (t: Throwable) {
            Log.w(TAG, "Unable to acquire MulticastLock", t)
        }
    }

    private fun releaseMulticastLock() {
        try {
            multicastLock?.let { if (it.isHeld) it.release() }
        } catch (_: Throwable) {
        } finally {
            multicastLock = null
        }
    }

    private fun createDiscoveryListener(serviceType: String): NsdManager.DiscoveryListener {
        return object : NsdManager.DiscoveryListener {
            override fun onDiscoveryStarted(regType: String) {
                Log.d(TAG, "NSD started: $regType")
            }

            override fun onServiceFound(serviceInfo: NsdServiceInfo) {
                if (!started.get()) return
                resolve(serviceInfo, serviceType)
            }

            override fun onServiceLost(serviceInfo: NsdServiceInfo) {
                val key = RecordKey(normalizeService(serviceType), serviceInfo.serviceName)
                resolvedRecords.remove(key)
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                    infoCallbacksApi34.remove(key)?.let { cb ->
                        try { nsdManager?.unregisterServiceInfoCallback(cb) } catch (_: Throwable) {}
                    }
                }
            }

            override fun onDiscoveryStopped(serviceType: String) {}
            override fun onStartDiscoveryFailed(serviceType: String, errorCode: Int) {
                Log.w(TAG, "NSD start failed for $serviceType: $errorCode")
            }

            override fun onStopDiscoveryFailed(serviceType: String, errorCode: Int) {}
        }
    }

    private fun resolve(serviceInfo: NsdServiceInfo, serviceType: String) {
        val mgr = nsdManager ?: return
        val normalized = normalizeService(serviceType)
        val key = RecordKey(normalized, serviceInfo.serviceName)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            if (infoCallbacksApi34.containsKey(key)) return
            val callback = object : NsdManager.ServiceInfoCallback {
                override fun onServiceInfoCallbackRegistrationFailed(errorCode: Int) {
                    infoCallbacksApi34.remove(key)
                }

                override fun onServiceUpdated(info: NsdServiceInfo) {
                    recordResolved(normalized, info)
                }

                override fun onServiceLost() {
                    resolvedRecords.remove(key)
                }

                override fun onServiceInfoCallbackUnregistered() {
                    infoCallbacksApi34.remove(key)
                }
            }
            infoCallbacksApi34[key] = callback
            try {
                mgr.registerServiceInfoCallback(serviceInfo, executor, callback)
            } catch (t: Throwable) {
                infoCallbacksApi34.remove(key)
                Log.w(TAG, "registerServiceInfoCallback failed", t)
            }
        } else {
            legacyResolveQueue.offer(serviceInfo)
            drainLegacyQueue()
        }
    }

    @Suppress("DEPRECATION")
    private fun drainLegacyQueue() {
        val mgr = nsdManager ?: return
        if (!started.get()) return
        if (!legacyResolving.compareAndSet(false, true)) return
        val next = legacyResolveQueue.poll()
        if (next == null) {
            legacyResolving.set(false)
            return
        }
        try {
            mgr.resolveService(next, object : NsdManager.ResolveListener {
                override fun onResolveFailed(serviceInfo: NsdServiceInfo, errorCode: Int) {
                    legacyResolving.set(false)
                    drainLegacyQueue()
                }

                override fun onServiceResolved(serviceInfo: NsdServiceInfo) {
                    recordResolved(normalizeService(serviceInfo.serviceType), serviceInfo)
                    legacyResolving.set(false)
                    drainLegacyQueue()
                }
            })
        } catch (t: Throwable) {
            legacyResolving.set(false)
            Log.w(TAG, "legacy resolveService failed", t)
        }
    }

    @Suppress("DEPRECATION")
    private fun recordResolved(serviceType: String, info: NsdServiceInfo) {
        val hostAddress = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            val addrs = info.hostAddresses
            (addrs.firstOrNull { it is Inet4Address } ?: addrs.firstOrNull())?.hostAddress
        } else {
            info.host?.hostAddress
        } ?: return

        val port = info.port
        if (port <= 0) return

        val txtArr = JSONArray()
        info.attributes.forEach { (k, v) ->
            if (v == null) {
                txtArr.put(k)
            } else {
                txtArr.put("$k=${String(v, StandardCharsets.UTF_8)}")
            }
        }

        val rec = JSONObject()
            .put("name", info.serviceName)
            .put("service", serviceType)
            .put("host", hostAddress)
            .put("port", port)
            .put("txt", txtArr)

        val key = RecordKey(serviceType, info.serviceName)
        resolvedRecords[key] = rec
        emitAll()
    }

    private fun emitAll() {
        val batch = JSONArray()
        for (item in resolvedRecords.values) {
            batch.put(item)
        }
        if (batch.length() > 0) {
            onRecordsUpdated(batch)
        }
    }

    private fun normalizeService(type: String): String {
        val trimmed = type.trim().trimEnd('.')
        return when {
            trimmed.contains("_airplay._tcp") -> "_airplay._tcp"
            trimmed.contains("_raop._tcp") -> "_raop._tcp"
            else -> trimmed
        }
    }
}
