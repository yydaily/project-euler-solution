#include <iostream>
#include <vector>

const long long MOD = 123454321;
const long long INV = 96007682; // 999999 * INV = 1 modulo MOD

long long series(long long count) {
    long long base = 1000000, power = 1;
    for (; count > 0; count >>= 1) {
        if ((count&1) != 0) power = power*base%MOD;
        base = base*base%MOD;
    }
    return (power-1+MOD)*INV%MOD;
}

long long solve(long long n) {
    int digits[] = {1,2,3,4,3,2};
    int pos = 0;
    long long total = 0;
    for (int i = 1; i <= 15 && i <= n; i++) {
        long long first = 0, tail = 0;
        for (int left = i; left > 0; pos = (pos+1)%6) {
            first = first*10+digits[pos];
            left -= digits[pos];
        }
        // The next term in this class appends exactly six digits.
        for (int j = 0; j < 6; j++) tail = tail*10+digits[(pos+j)%6];
        long long count = (n-i)/15+1, shift = tail*INV%MOD;
        total += (first+shift)*series(count)%MOD-(count%MOD)*shift%MOD;
    }
    return (total%MOD+MOD)%MOD;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
