from __future__ import annotations
import uuid

import networkx as nx
import matplotlib.pyplot as plt

class cCell:
    def __init__(self, id: int):
        self.id = id
        self.internalId = uuid.uuid4()
        self.next = []
        self.prev = []
        self._mark = False

    def addNext(self, c : cCell, both = True):
        if not c in self.next:
            self.next.append(c)
        
        if both:
            c.addPrev (self, both = False)

    def addPrev(self, c : cCell, both = True):
        if not c in self.prev:
            self.prev.append(c)
        
        if both:
            c.addNext (self, both = False)

    def hasSuccesseur(self):
        return (len(self.next) > 0)

    def getNbArcSortant(self):
        return  len(self.next)

    def getChildren(self):
        return  self.next

    def getParents(self):
        return  self.prev

    def getIdAsInt(self) -> int:
        return  self.id

    def isMark(self):
        return  self._mark

    def mark(self, _mark : bool = True):
        self._mark = _mark

    def __str__ (self):
        # return f"[id:{self.id:03d} - {str(self.internalId)}]"
        retour = f"[id:{self.id:03d}]"
        return retour
 
    def __eq__ (self, o):
        if isinstance(o, int):
            return self.id == int(o)
        if isinstance(o, cCell):
            return self.id == o.id
        if isinstance(o, str):
            return self.id == int(o)
        return False

    def __lt__ (self, o):
        if isinstance(o, cCell):
            return self.id < o.id
        return False

    



class cGraph:
    def __init__(self):
        self.roots = []
        self.cells = []
    
    def getNbCell(self):
        return len (self.cells)

    def getNbRoot(self):
        return len (self.roots)

    def getNbArc(self):
        nbARc : int = 0
        for c in self.cells:
            nbARc += c.getNbArcSortant()
        return nbARc
    
    def resetMark(self):
        for c in self.cells:
            c.mark(False)


    def contains(self, c : cCell):
        if c in self.cells:
            return True
        return False

    def containsId(self, cellId : int):
        for c in self.cells:
            if c.getIdAsInt() == cellId:
                return True
        return False
    
    def getCellById(self, cellId : int):
        for c in self.cells:
            if c == cellId:
                return c
        return None
        
    def addCell(self, c : cCell):
        if self.contains(c):
            return
        self.cells.append(c)
        self.roots.append(c)
        return

    def getRoots(self):
        retour = []
        if (len(self.roots) == 0): 
            
            cMin : cCell = self.cells[0]
            for c in self.cells:
                if c < cMin:
                    cMin = c 

            retour.append(cMin)

            #retour.append(self.cells[0])
            return retour
            
        return self.roots

    def removeRoot(self, c : cCell):
        if c in self.roots: 
            self.roots.remove(c)
        print (f"Roots {len(self.roots)}")
        return


    def arc(self, cFrom : cCell, cTo: cCell):
        self.addCell(cFrom)
        self.addCell(cTo)

        cFrom.addNext(cTo)
        self.removeRoot(cTo)
        return
    
    def existeChemin(self, depart: cCell, arrivee: cCell) -> bool :
        if not (self.contains(depart) and self.contains(arrivee)):
            return False
        
        if depart == arrivee:
            return True
        
        for c in depart.getChildren():
            if c == arrivee:
                return True
            
        isUnchemin = False
        for c in depart.getChildren():
            isUnchemin = self.existeChemin (c, arrivee)
            if isUnchemin:
                break
        
        return isUnchemin

    def aPourEnfant(self, depart: cCell, enfant: cCell) -> bool :
        if not (self.contains(depart) and self.contains(enfant)):
            return False
        
        for c in depart.getChildren():
            if c == enfant:
                return True
        return False

    def aPourAncetre(self, depart: cCell, ancetre: cCell) -> bool :
        if not (self.contains(depart) and self.contains(ancetre)):
            return False
        
        if depart == ancetre:
            return True
        
        for c in depart.getParents():
            if c == ancetre:
                return True
            
        isUnchemin = False
        for c in depart.getParents():
            isUnchemin = self.aPourAncetre (c, ancetre)
            if isUnchemin:
                break
        
        return isUnchemin


    def __str__(self):
        for i in self.roots:
            self.print_tree (i, False)
        return ""

    def print_tree(self, c: cCell, last=True, header=''):
        self.resetMark()
        self.__print_tree(c, last, header)

    def __print_tree(self, c: cCell, last=True, header=''):
        c.mark()
        elbow = "└──"
        pipe = "│  "
        tee = "├──"
        blank = "   "
        print(header + (elbow if last else tee) + str(c))
        if c.hasSuccesseur():
            children = c.getChildren()
            x : cCell
            for i, x  in enumerate(children):
                if x.isMark():
                    continue
                self.__print_tree(x, header=header + (blank if last else pipe), last=(i == len(children) - 1))


    def buildGraph (self, G: nx.DiGraph, r: cCell):  
        r.mark()
        if len (r.getChildren()) == 0:
            G.add_node (r.id)
            return
           
        for c in r.getChildren():
            G.add_edge(r.id, c.id)

            if c.isMark():
                continue

            self.buildGraph(G, c)
        return

    def print_graph(self, r: cCell):
        G = nx.DiGraph()
        options = {
            "font_size": 10,
            "node_size": 300,
            "node_color": "white",
            "edgecolors": "black",
            "linewidths": 2,
            "width": 2,
        }
        
        self.resetMark()
        self.buildGraph (G, r)
        pos = {r.id: (0, 0)}
        pos = nx.circular_layout(G)
        nx.draw_networkx(G, pos, **options)
        #nx.draw_networkx(G,  **options)

        # Set margins for the axes so that nodes aren't clipped
        ax = plt.gca()
        ax.margins(0.01)
        plt.axis("off")
        plt.show()

