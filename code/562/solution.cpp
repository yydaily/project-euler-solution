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

static long long isqrt(long long x) {
    long long y = (long long)std::sqrt(x);
    if (y*y > x) return y-1;
    return (y+1)*(y+1) <= x ? y+1 : y;
}

long long solve(long long r) {
    long long cap = 4*r*r, best = cap-std::min(10000LL, 4*r-2);
    long long projection = cap, side1 = 0, side2 = 0;
    long long gap = cap-best, maxX = isqrt(cap/2);
    // For a possible doubled midpoint (a,-b), bound t = b*x+a*y first.
    for (long long a = 0; a*a <= gap; ++a) {
        for (long long b = 0; a*a+b*b <= gap; ++b) {
            long long h = a*a+b*b;
            if (h == 0) continue;
            long long limit = (gap-h)/2;
            long long lower = h*(cap-gap)-limit*limit;
            long long upper = isqrt(h*(cap-h));
            if (upper*upper < lower) continue;
            long long lo = std::max(1LL, (b*isqrt(lower)-a*limit)/h);
            long long hi = std::min(maxX, (b*upper+a*limit)/h);
            for (long long x = lo; x <= hi; ++x) {
                long long y = isqrt(cap-x*x);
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
        }
    }
    if (side1 == 0) throw std::logic_error("widen search band");
    return std::llround(std::sqrt((long double)best*side1*side2)/(2*r));


}

int main() {
    std::cout << solve(10000000) << '\n';
}
