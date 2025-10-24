
from typing import TypeVar
import re

class cInputDataParser:
    def __init__(self):
        pass

    cInputDataParser = TypeVar("cInputDataParser")
    def parse(self, s: str) -> cInputDataParser :
        pass

class cInputDataParserJour1 (cInputDataParser):
    def __init__(self):
        super()
        self.a = 0
        self.b = 0

    def __str__(self):
        return f"[{self.a:05d},{self.b:05d}]"

    cInputDataParserJour1 = TypeVar("cInputDataParserJour1")
    def parse(self, s: str) -> cInputDataParserJour1 :
        regex = r"(\d+)\s+(\d+)"
        matches = re.finditer(regex, s, re.IGNORECASE)

        a = 0
        b = 0
        for _, match in enumerate(matches, start=1):
            a  = int(match.group(1))
            b  = int(match.group(2))
        
        r = cInputDataParserJour1()
        r.a = a
        r.b = b

        return r
