#!/usr/bin/env kotlin

// Fetches the changelog of a release and prints its date.
@file:DependsOn("com.squareup.okhttp3:okhttp:4.12.0")
@file:DependsOn(
    "com.google.guava:guava:33.2.1-jre"
)
@file  :	DependsOn
    (

        "org.jetbrains.kotlinx:kotlinx-datetime-jvm:0.6.0"
    )

val client = okhttp3.OkHttpClient()
println(kotlinx.datetime.Clock.System.now())
