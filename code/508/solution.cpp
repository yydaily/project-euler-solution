#include <iostream>
#include <vector>
#include <map>
#include <array>

const long long MOD = 1000000007;
using Box = std::array<long long, 4>;
std::map<Box, long long> memo;

long long floor4(long long x) {
    return x >= 0 ? x/4 : -((-x+3)/4);
}

long long rectangle(long long x0, long long x1, long long y0, long long y1) {
    if (x0 == 0 && x1 == 0 && y0 == 0 && y1 == 0) return 0;
    Box key{x0,x1,y0,y1};
    if (memo.count(key)) return memo.at(key);
    long long total = 0;
    for (int mask = 0; mask < 16; mask++) {
        int i = mask&1, j = (mask>>1)&1, k = (mask>>2)&1, l = mask>>3;
        // Four low digits contribute u+vi. The next place has weight -4.
        int u = i-j+2*l, v = j-2*k+2*l;
        long long a = floor4(u-x1+3), b = floor4(u-x0);
        long long c = floor4(v-y1+3), d = floor4(v-y0);
        if (a > b || c > d) continue;
        long long size = (b-a+1)%MOD*((d-c+1)%MOD)%MOD;
        total += (i+j+k+l)*size+rectangle(a,b,c,d);
    }
    total %= MOD;
    memo[key] = total;
    return total;
}

long long solve(long long n) {
    return rectangle(-n,n,-n,n);
}

int main() {
    std::cout << solve(1000000000000000LL) << '\n';
}
