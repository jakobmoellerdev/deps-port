#!/usr/bin/env kotlin
@file:DependsOn("com.github.ajalt.clikt:clikt-jvm:4.4.0")
@file:DependsOn(":jackson-databind:2.17.1") // no group
@file:DependsOn("com.fasterxml.jackson.core::2.17.1") // no artifact
@file:DependsOn("com.fasterxml.jackson.core:jackson-databind:") // no version

object Cli : com.github.ajalt.clikt.core.CliktCommand() {
    override fun run() = echo("done")
}

Cli.main(args)
