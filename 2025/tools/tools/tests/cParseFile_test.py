from pathlib import Path

import tools

import os
print(os.getcwd())
print(os.listdir())

import tools
print(tools.__file__)

class TestClass:
    def test_mytest(self):
        x = tools.cParseFile("./toto.txt")
        self.value = 1
        assert self.value == 1

