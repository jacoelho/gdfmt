extends SceneTree
enum Kind {A,B = 5}
const LIMIT:=10
var total : int = 0 :
  get: return total
  set(value):
    total=value
class Inner:
  var x = 1
  func twice (n:int = 2) -> int :
    return n*2
func apply(f : Callable, value) :
  return f.call(value)
func _init() :
  var out = [ - 2 ** 2, -2 ** 2, 7 %3, 1 if false else 0 ]
  out.append(apply(func (x) : return x+1, 3))
  out.append(apply(func(x):
    match x:
      1,2:
        return "low"
      _:
        if x > LIMIT: return "high"
    return "mid"
  , 7))
  var table = { "k" : [
  1,
      2], "n":func():
    total += 1
    return total
  }
  out.append(table["k"] [1])
  out.append(table.n.call())
  out.append(Inner.new() . twice(4))
  out.append(Kind.B)
  out.append(&"name" == &"name")
  out.append(r"\d" + 'it "is"')
  var long = 1 +\
    2
  out.append(long)
  print("result ", out)
  quit()
