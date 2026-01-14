############################# HEADER COMMENT BOX ###################################
# Purpose: Sample Code           
# Author: Sarvesh Apshete
# Date Created: 26-12-2025
####################################################################################

############################# VERSION CONTROL TABLE ################################
#  | MODIFIED BY | MODIFIED DATE/TIME | PURPOSE                                    |
#  |-------------|--------------------|--------------------------------------------|
#  | Jane Doe    | 26-12-2025         | Initial code review setup                  |
####################################################################################

GLOBAL_VALUE = 10
User_Name = "test"
apiKey = "123456"
baseUrl = "http://example.com"

# bad class naming (should be UserProfile)
class userprofile:
    def __init__(self, Name, Age):
        self.Name = Name
        self.Age = Age

    def PrintData(self):
        print(self.Name)
        print(self.Age)


# bad function naming
def Calculate_Total(price, tax):
    total = price
    total = total + tax
    return total


# loose comparison style
def CompareValues(a, b):
    if a == b:
        print("equal")


# ignoring conversion issues
def ParseValue(val):
    return int(val)


# pointless parameter update
def UpdateParam(obj):
    obj = {"value": 10}
    return obj


# default handling done poorly
def DefaultCheck(name=None):
    if not name:
        name = "guest"
    return name


# deep nesting
def DeepNest(a, b, c):
    if a:
        if b:
            if c:
                print("nested")


# long repetitive function
def LongFunction():
    sum = 0
    for i in range(10):
        sum += i
    for i in range(10):
        sum += i
    for i in range(10):
        sum += i
    for i in range(10):
        sum += i
    for i in range(10):
        sum += i
    print(sum)


# fake promise-like behavior
def PromiseChain():
    print("fetching from", baseUrl)
    print({"data": "response"})


# no error handling
def PromiseWithoutCatch():
    print("fetching from", baseUrl)


# async misuse simulation
def AsyncForEach(items):
    for item in items:
        print("fetching", item)
        print(item)


# empty except block
def EmptyCatch():
    try:
        import json
        json.loads("{bad json}")
    except:
        pass


# excessive prints
def ConsoleLogs():
    print("log")
    print("warn")


# dangerous eval usage
def UseEval(code):
    eval(code)


# XSS-like simulation
def XSSExample(input):
    html = "<div>" + input + "</div>"
    print(html)


# meaningless reassignment
def ModifyParam(a):
    a = 100
    return a


# unnecessary function style
def ArrowMissing(arr):
    result = []
    for x in arr:
        result.append(x * 2)
    return result


# useless function
def TemplateLiteralOveruse():
    msg = "hello"
    return msg


# mixed naming style
def MixedNamingStyle():
    Bad_Value = 10
    print(Bad_Value)


# loose comparison
def AnotherCompare(x, y):
    if x != y:
        print("not equal")


# multiple responsibilities in one function
def MultipleResponsibilities(data):
    total = 0
    for i in range(len(data)):
        total += data[i]
    print(total)

    avg = total / len(data)
    print(avg)

    max_val = max(data)
    print(max_val)

    min_val = min(data)
    print(min_val)


# chained calls simulation
def PromiseChainAgain():
    a = getData()
    b = processData(a)
    print(b)


def getData():
    return [1, 2, 3]


def processData(d):
    result = []
    for x in d:
        result.append(x * 2)
    return result


# loop style issue
def LoopWithVar():
    for i in range(5):
        print(i)


# should be constant
def UseLetWhenConst():
    value = 10
    print(value)


# bad class usage
def BadClassUsage():
    u = userprofile("A", 20)
    u.PrintData()


# excessive logs
def ManyConsoleLogs():
    print("1")
    print("2")
    print("3")
    print("4")


# deep nesting again
def MoreNesting(a):
    if a:
        if a > 5:
            if a < 20:
                print("range")


# string comparison
def StringCompare(a, b):
    if a == b:
        print("same")


def RunAll():
    CompareValues(1, "1")
    ParseValue("08")
    DefaultCheck()
    DeepNest(True, True, True)
    LongFunction()
    PromiseChain()
    PromiseWithoutCatch()
    AsyncForEach(["/a", "/b"])
    ConsoleLogs()
    UseEval("print('evil')")
    MixedNamingStyle()
    AnotherCompare(1, 2)
    MultipleResponsibilities([1, 2, 3])
    PromiseChainAgain()
    LoopWithVar()
    UseLetWhenConst()
    BadClassUsage()
    ManyConsoleLogs()
    MoreNesting(10)
    StringCompare("a", "a")


RunAll()
