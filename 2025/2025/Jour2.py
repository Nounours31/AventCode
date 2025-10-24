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

# Les niveaux sont tous en augmentation ou en diminution.
# Deux niveaux adjacents diffèrent d'au moins un et d'au plus trois.

UNKNOWN : int = 0
INITIATING : int = 1
CROISSANT : int = 2
DECROISSANT : int = 3
MAX_STEP: int = 4

def action (line:str) -> int:
    type : int = UNKNOWN
    prev : int = -1
    next : int = -1
    for x in line:
        if type == UNKNOWN:
            prev = next = x
            type = INITIATING
            continue
        
        prev = next
        next = x

        if type == INITIATING:
            if prev > next:
                type = DECROISSANT
            elif prev == next:
                print (f" KO egalité - impossible de savoir si strictement monotone")
                return 1
            else:
                type =  CROISSANT

        
        isOK = False
        if (((prev > next) and (type == DECROISSANT)) or ((prev < next) and (type == CROISSANT))) :
            if abs (prev - next) < MAX_STEP :
                isOK = True

        if not isOK:
            if (((prev < next) and (type == DECROISSANT))):
                print ("   Devrait etre decroissante")

            elif (((prev > next) and (type == CROISSANT))):
                print ("   Devrait etre croissante")

            elif abs (prev - next) >= MAX_STEP :
                print (f"   pas >= {MAX_STEP}")

            elif abs (prev - next) < 1 :
                print (f" KO egalite")

            else :
                print (f" pb inconnu")

            return 1

    return 0

def part1(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()

        nbRulesFalse : int = 0
        nbRules : int = 0
        while sline:
            # extract donnees
            sub_line = sline.split(" ")

            line = []
            for intAsStr in sub_line:
                intAsStr.removesuffix("\n")

                if intAsStr == "":
                    continue
                
                i : int = int(intAsStr)
                line.append (i)

            print (f"Line:{line}")
            nbRules += 1
            nbRulesFalse += action (line)
            print (f"nbRules {nbRules} -- nbRulesFalse {nbRulesFalse} --- nbRulesOK {nbRules-nbRulesFalse}")    
            sline = f.readline()

        print (f"**** nbRules {nbRules} -- nbRulesFalse {nbRulesFalse} --- nbRulesOK {nbRules-nbRulesFalse}")    

def part2(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()

        nbRulesFalse : int = 0
        nbRules : int = 0
        while sline:
            # extract donnees
            sub_line = sline.split(" ")

            line = []
            for intAsStr in sub_line:
                intAsStr.removesuffix("\n")

                if intAsStr == "":
                    continue
                
                i : int = int(intAsStr)
                line.append (i)

            print (f"Line:{line}")
            nbRules += 1
            nbRulesFalseTest = action (line)
            if nbRulesFalseTest == 1:
                isOK = False
                for i  in range (0, len(line), 1):
                    newline = []
                    for j in range (0, i, 1):
                        newline.append(line[j])
                    for j in range (i+1, len(line), 1):
                        newline.append(line[j])

                    nbRulesFalseTest = action (newline)
                    if nbRulesFalseTest == 0:
                        isOK = True
                        break
                if not isOK:
                    nbRulesFalse += 1

            print (f"nbRules {nbRules} -- nbRulesFalse {nbRulesFalse} --- nbRulesOK {nbRules-nbRulesFalse}")    
            sline = f.readline()

        print (f"**** nbRules {nbRules} -- nbRulesFalse {nbRulesFalse} --- nbRulesOK {nbRules-nbRulesFalse}")    


            
part2("./data/jour2/data1.2")
