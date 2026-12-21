#include <iostream>
#include <algorithm>
#include <numeric>
#include <vector>
using Int = long long;
using Wide = __int128;
constexpr Int mod = 136101521;

// Saturate as soon as a factor alone makes the product too large.
Wide value(Int k, int i, int j, Wide limit) {
    Wide t = Wide(k)*(k+1)/2, cap = limit/t;
    Wide x = 0, y = 1, left = 1;
    for (int r = 1; r < j; ++r) {
        if (r == i) left = y;
        Wide next = (4*k+2)*y-x;
        if (next > cap) return limit+1;
        x = y;
        y = next;
    }
    return left > cap/y ? limit+1 : t*left*y;
}

Int inverse(Int n) {
    return n == 1 ? 1 : mod - (mod/n)*inverse(mod%n)%mod;
}

Int subtotal(int i, int j, Wide limit) {
    Int lo = 0, hi = 1;
    while (value(hi, i, j, limit) <= limit) {
        lo = hi;
        hi *= 2;
    }
    while (hi-lo > 1) {
        Int mid = (hi+lo)/2;
        if (value(mid, i, j, limit) <= limit) lo = mid;
        else hi = mid;
    }
    int size = std::min<Int>(lo, i+j+1);
    std::vector<Int> row(size);
    for (int k = 1; k <= size; ++k) row[k-1] = value(k,i,j,limit)%mod;
    Int total = 0, choose = 1;
    for (int r = 0; r < size; ++r) {
        choose = choose*((lo-r)%mod)%mod*inverse(r+1)%mod;
        total = (total+choose*row[0])%mod;
        for (int s = 0; s+1 < size-r; ++s)
            row[s] = (row[s+1]-row[s]+mod)%mod;
    }
    return total;
}

Int solve() {
    Wide limit = 1;
    for (int i = 0; i < 35; ++i) limit *= 10;
    Int total = 0;
    for (int j = 2; value(1,1,j,limit) <= limit; ++j)
        for (int i = 1; i < j; ++i)
            if (std::gcd(i,j) == 1) total += subtotal(i,j,limit);
    return total%mod;
}

int main() {
    std::cout << solve() << '\n';
}
