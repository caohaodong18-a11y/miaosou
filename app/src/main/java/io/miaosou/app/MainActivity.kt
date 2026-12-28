package io.miaosou.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.lifecycle.viewmodel.compose.viewModel
import io.miaosou.app.ui.MiaoSouApp
import io.miaosou.app.ui.MiaoSouViewModel

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            val vm: MiaoSouViewModel = viewModel()
            MiaoSouApp(vm = vm)
        }
    }
}
