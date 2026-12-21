from math import cos, exp, log, pi, sin


# Each constant is rounded to 24 places. See constants.py.
def solve():
    n = 10**6
    x, y = -2.088843015613044, 7.461489285654254
    k = int(-n*x/log(10))-1
    m = round(n*y/(2*pi))
    real = (k*2302585092994045684017991 - n*2088843015613043855957087)/10**24
    phase = (n*7461489285654254556906117 - m*6283185307179586476925287)/10**24
    f = 2/3 + 2*exp(real)*(x*cos(phase)+y*sin(phase))/(x*x+y*y)
    return f"{f:.15f}"[2:].replace("6", "")[:8]


if __name__ == "__main__":
    print(solve())
