#include <iostream>
#include <vector>
#include <algorithm>

const long long MASK = (1LL << 60)-1;

long long search(long long n, long long k, long long x, long long parent, long long low, long long high, bool leftFirst) {
    if (k >= n) return x;
    long long even = (3*x+2*parent)&MASK, odd = (2*x+3*parent)&MASK;
    // Evaluate one or two complete levels directly.
    if (2*k >= n) return MASK-std::max(even, odd);
    if (2*k+1 < n && 4*k >= n) {
        long long left = std::max((3*even+2*x)&MASK, (2*even+3*x)&MASK);
        long long right = std::max((3*odd+2*x)&MASK, (2*odd+3*x)&MASK);
        return std::min(left, right);
    }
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
