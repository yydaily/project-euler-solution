#include <iostream>
#include <algorithm>
#include <map>
#include <set>
#include <vector>
using Int = long long;
using Bits = unsigned __int128;

Int bound(int n) {
    int odd = n;
    while (odd%2 == 0) odd /= 2;
    if (odd == 1) return 1;
    Int power = 2;
    while (power%odd != 1 && power%odd != odd-1) power *= 2;
    return (power-1)*(n/odd);
}

std::vector<Int> divisors(Int v) {
    std::vector<Int> out{1};
    for (Int p = 2; v > 1; ++p) {
        if (p*p > v) p = v;
        int size = out.size();
        Int power = 1;
        while (v%p == 0) {
            v /= p;
            power *= p;
            for (int i = 0; i < size; ++i) out.push_back(out[i]*power);
        }
    }
    std::sort(out.begin(), out.end());
    return out;
}

int degree(Bits v) {
    int d = -1;
    for (; v; v >>= 1) ++d;
    return d;
}

Bits fixedCount(int n, Int steps) {
    Bits one = 1, mask = (one << n)-1, v = 1;
    int shift = 1;
    while (steps > 0) {
        if (steps%2 == 1) {
            Bits left = (v << shift) | (v >> (n-shift));
            Bits right = (v >> shift) | (v << (n-shift));
            v = (left ^ right) & mask;
        }
        steps /= 2;
        shift = 2*shift%n;
    }
    // Polynomial gcd over GF(2).
    Bits a = (one << n) | 1, b = v ^ 1;
    while (b) {
        if (a < b) std::swap(a,b);
        if (b) a ^= b << (degree(a)-degree(b));
    }
    return one << degree(a);
}

Int solve(int limit) {
    std::set<Int> periods;
    for (int n = 3; n <= limit; ++n) {
        std::map<Int,Bits> counts;
        for (Int k : divisors(bound(n))) {
            Bits exact = fixedCount(n,k);
            for (auto [d,v] : counts)
                if (k%d == 0) exact -= v;
            if (exact) {
                counts[k] = exact;
                periods.insert(k);
            }
        }
    }
    Int total = 0;
    for (Int k : periods) total += k;
    return total;
}

int main() {
    std::cout << solve(100) << '\n';
}
