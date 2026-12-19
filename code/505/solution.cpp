#include <iostream>
#include <vector>
#include <algorithm>

const long long MASK = (1LL << 60)-1;

long long search(long long n, long long k, long long x, long long parent, long long low, long long high, bool leftFirst) {
    if (k >= n) return x;
    long long even = (3*x+2*parent)&MASK, odd = (2*x+3*parent)&MASK;
    // Reflection reverses the endpoints of the search window.
    for (int i = 0; i < 2; i++) {
        int child = leftFirst ? i : 1-i;
        long long y = search(n, 2*k+child, child == 0 ? even : odd, x,
                        MASK-high, MASK-low, !leftFirst);
        high = std::min(high, MASK-y);
        if (high <= low) break;
    }
    return high;
}

int main() {
    std::cout << search(1000000000000LL, 1, 1, 0, 0, MASK, false) << '\n';
}
