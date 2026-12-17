cmake_minimum_required(VERSION 3.31.6)

project(craftd LANGUAGES C)

set(CMAKE_C_STANDARD 23)
set(CMAKE_C_STANDARD_REQUIRED ON)

add_executable(craftd
        src/main.c
        src/helpers/print.c
        src/helpers/minecraft.c
        src/helpers/json.c
)

target_include_directories(craftd PRIVATE
        ${CMAKE_CURRENT_SOURCE_DIR}/include
)

find_library(UUID_LIBRARY uuid REQUIRED)
target_link_libraries(craftd PRIVATE ${UUID_LIBRARY})