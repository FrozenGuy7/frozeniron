find_package(Git)
if (GIT_EXECUTABLE)
    execute_process(
            COMMAND ${GIT_EXECUTABLE} status --porcelain
            OUTPUT_VARIABLE DIRTY_STRINGS
    )

    # the exact tag for a tagged build, otherwise the tag plus the commits since it (v0.6.0-13-gbdb8b38),
    # the same string the installer shows (util/version.go)
    execute_process(
            COMMAND ${GIT_EXECUTABLE} describe --tags --dirty --always
            OUTPUT_VARIABLE HOOK_VERSION
            RESULT_VARIABLE ERROR_CODE
            OUTPUT_STRIP_TRAILING_WHITESPACE
    )

    if (NOT DIRTY_STRINGS STREQUAL "")
        string(TIMESTAMP date "%Y-%m-%d %H:%M")
        string(CONCAT HOOK_VERSION ${HOOK_VERSION} ", " ${date})
    endif ()
endif ()


if (HOOK_VERSION STREQUAL "")
    set(HOOK_VERSION unknown)
    message(WARNING "Failed to determine version from Git tags. Using default version \"${HOOK_VERSION}\".")
endif ()

configure_file(${SRC} ${DST} @ONLY)
