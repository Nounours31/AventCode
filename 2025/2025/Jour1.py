import os
print(os.getcwd())
print(os.listdir())
print (f"Python Path : {os.getenv("PYTHONPATH")}")
#      module.fichier          classe 
# from tools.cParseFile import cParseFile

#      module.fichier           
import tools.cParseFile
from tools.cSort import cSort

import cInputParser

import math

parser = tools.cParseFile.cParseFile("./data/jour1/data1.2", vscode = "./2025/")
linedecoder = cInputParser.cInputDataParserJour1()
info = parser.asListOfStruct(linedecoder)
i: int = 1
for x in info:
    print (f"i: {i:05d} -- {x}")
    i+=1

list1 = []
list2 = []
for x in info:
    list1.append(x.a)
    list2.append(x.b)


l : int = len(info)
s : cSort = cSort()
s.quickSort(list1, 0, l - 1)
s.quickSort(list2, 0, l - 1)
print (f"List1 -- {list1}")
print (f"List2 -- {list2}")


ldistance : int = 0
distance : int = 0
for i in range (0,l):
    ldistance = (abs (list1[i] - list2 [i]))
    print (f"i:{i}/{l}  ldistance: {ldistance:5d}")
    distance += ldistance

print (f"Distance: {distance:05d}")


ldistance : int = 0
distance : int = 0
for i in list1:
    nbOcc : int = 0
    for j in list2:
        if j == i:
            nbOcc += 1
    ldistance = i * nbOcc
    print (f"i:{i}/{l}  ldistance: {ldistance:5d}")
    distance += ldistance
print (f"Distance: {distance:05d}")



