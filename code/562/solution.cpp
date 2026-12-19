#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>
#include <stdexcept>

bool fits(long long x, long long y, long long gap) {
    // Test the two closest parity-compatible values on either side of a*x/y.
    for (long long a = x%2; a*a <= gap; a += 2) {
        long long b = a*x/y;
        b -= (b+y)%2;
        for (long long t = b; t <= b+2; t += 2) {
            if (a*a+t*t+2*std::abs(a*x-t*y) <= gap) return true;
        }
    }
    return false;
}

long long inverse(long long x, long long y) {
    long long mod = y, a = 1, b = 0;
    while (y != 0) {
        long long r = x%y, next = a-x/y*b;
        x = y;
        y = r;
        a = b;
        b = next;
    }
    return x == 1 ? (a+mod)%mod : -1;
}

long long solve(long long r) {
    long long cap = 4*r*r, best = cap-std::min(10000LL, 4*r-2);
    long long projection = cap, side1 = 0, side2 = 0;
    for (long long x = 1; 2*x*x <= cap; ++x) {
        long long y = (long long)std::sqrt(cap-x*x);
        for (; y >= x; --y) {
            long long length = x*x+y*y;
            if (length < best) break;
            long long v = inverse(x,y);
            if (v < 0 || !fits(x,y,cap-length)) continue;
            long long u = (x*v-1)/y;
            long long dot = x*u+y*v;
            long long near = std::min(dot, length-dot);
            if (length > best || near < projection) {
                best = length;
                projection = near;
                side1 = u*u+v*v;
                side2 = (x-u)*(x-u)+(y-v)*(y-v);
            }
        }
    }
    if (side1 == 0) throw std::logic_error("widen search band");
    return std::llround(std::sqrt((long double)best*side1*side2)/(2*r));


}

int main() {
    std::cout << solve(10000000) << '\n';
}
