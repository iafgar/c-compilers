#! /bin/bash

find . -type f | grep go$ | xargs wc -l
