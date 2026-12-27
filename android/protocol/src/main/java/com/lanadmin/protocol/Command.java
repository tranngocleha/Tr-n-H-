package com.lanadmin.protocol;

/** Thứ tự phải giống enum Command trong LanAdmin.Core/Protocol.cs. */
public enum Command {
    HELLO, AUTH, SCREENSHOT, LOCK, MESSAGE, SHUTDOWN, RESTART, CANCEL_SHUTDOWN, OK, ERROR, INPUT,
    FILE_START, FILE_CHUNK, FILE_END, SET_BLOCKS, GET_BLOCKS, GET_INFO, GET_ACTIVITY
}
