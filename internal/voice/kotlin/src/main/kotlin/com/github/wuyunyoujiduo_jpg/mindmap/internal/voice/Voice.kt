package com.github.wuyunyoujiduo_jpg.mindmap.internal.voice

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Bundle
import android.speech.RecognitionListener
import android.speech.RecognizerIntent
import android.speech.SpeechRecognizer
import dev.mygo.Native
import dev.mygo.NativeException
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow

// Speech heard by Android's SpeechRecognizer, in Chinese, on the UI
// thread (the interface is //mygo:mainthread, and so is the flow). The
// microphone (RECORD_AUDIO, mygo.json) is asked for from the activity the
// first time; its answer comes to the activity, which is MyGo's, so the
// flow looks until it is given, a minute at most. A phone with no
// recognizer (no Google's, as many sold in China) says so: the
// keyboard's voice input is the way there.

fun makeListener(): Listener = SystemListener()

private class SystemListener : Listener {
    override fun available(): Boolean = SpeechRecognizer.isRecognitionAvailable(Native.context)

    override fun listen(): Flow<Heard> = callbackFlow {
        val ctx = Native.context
        if (!SpeechRecognizer.isRecognitionAvailable(ctx)) {
            throw NativeException("voice", 1, "这台手机没有语音识别服务，可以用输入法的语音输入")
        }
        if (ctx.checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
            val act = Native.activity ?: throw NativeException("voice", 2, "没有麦克风权限")
            act.requestPermissions(arrayOf(Manifest.permission.RECORD_AUDIO), 7301)
            var waited = 0
            while (ctx.checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
                if (waited >= 60_000) {
                    throw NativeException("voice", 2, "没有麦克风权限：在系统设置里允许 MyMind 使用麦克风")
                }
                delay(300)
                waited += 300
            }
        }
        val rec = SpeechRecognizer.createSpeechRecognizer(ctx)
        val words = { b: Bundle? -> b?.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)?.firstOrNull() ?: "" }
        rec.setRecognitionListener(object : RecognitionListener {
            override fun onPartialResults(b: Bundle?) {
                val w = words(b)
                if (w.isNotEmpty()) trySend(Heard(w, false))
            }

            override fun onResults(b: Bundle?) {
                trySend(Heard(words(b), true))
                close()
            }

            override fun onError(error: Int) {
                when (error) {
                    SpeechRecognizer.ERROR_NO_MATCH, SpeechRecognizer.ERROR_SPEECH_TIMEOUT -> {
                        trySend(Heard("", true))
                        close()
                    }
                    else -> close(NativeException("voice", error.toLong(), said(error)))
                }
            }

            override fun onReadyForSpeech(params: Bundle?) {}
            override fun onBeginningOfSpeech() {}
            override fun onRmsChanged(rmsdB: Float) {}
            override fun onBufferReceived(buffer: ByteArray?) {}
            override fun onEndOfSpeech() {}
            override fun onEvent(eventType: Int, params: Bundle?) {}
        })
        rec.startListening(
            Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH)
                .putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
                .putExtra(RecognizerIntent.EXTRA_LANGUAGE, "zh-CN")
                .putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true),
        )
        awaitClose {
            rec.cancel()
            rec.destroy()
        }
    }

    private fun said(error: Int): String = when (error) {
        SpeechRecognizer.ERROR_NETWORK, SpeechRecognizer.ERROR_NETWORK_TIMEOUT -> "语音识别要联网，网络不通"
        SpeechRecognizer.ERROR_AUDIO -> "麦克风用不了"
        SpeechRecognizer.ERROR_INSUFFICIENT_PERMISSIONS -> "没有麦克风权限"
        SpeechRecognizer.ERROR_RECOGNIZER_BUSY -> "语音识别正忙，稍后再试"
        else -> "语音识别出错（$error）"
    }
}
