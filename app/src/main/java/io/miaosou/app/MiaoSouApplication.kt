package io.miaosou.app

import android.app.Application
import io.miaosou.app.data.MiaoSouApiClient
import io.miaosou.app.data.MiaoSouStore
import io.miaosou.app.engine.EngineProcessManager

class MiaoSouApplication : Application() {
    lateinit var store: MiaoSouStore
        private set
    lateinit var engineManager: EngineProcessManager
        private set
    lateinit var apiClient: MiaoSouApiClient
        private set

    override fun onCreate() {
        super.onCreate()
        store = MiaoSouStore(this)
        engineManager = EngineProcessManager(this)
        apiClient = MiaoSouApiClient()
    }

    override fun onTerminate() {
        engineManager.stop()
        super.onTerminate()
    }
}
