#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


// z = g*r*u^2, w = g*s*v^2. Sum all admissible g at once.
long long tail(long long x, long long y, long long r, long long s, long long limit) {
    // Since g and v are positive, s <= b < a+x+y and u <= limit.
    if (s >= r*limit*limit+x+y) return 0;
    long long total = 0;
    for (long long u = 1; r*u*u*u*u <= s*limit*limit; ++u) {
        long long a = r*u*u;
        long long v = (long long)std::sqrt(a/s);
        if (s*v*v < a) ++v;
        for (; u*v <= limit && s*v*v < std::min(3*a, a+x+y); ++v) {
            long long b = s*v*v;
            long long lo = (y+a-1)/a, hi = limit/(u*v);
            if (b > a) hi = std::min(hi, (x+y-1)/(b-a));
            int step = 1;
            if ((a+b)%2 == 1) {
                if (lo%2 != (x+y)%2) ++lo;
                step = 2;
            } else if ((x+y)%2 == 1) continue;
            if (lo > hi || gcd(a, b) != 1) continue;
            long long count = (hi-lo)/step+1;
            long long sum = count*(2*lo+(count-1)*step)/2;
            total += count*(x+y)+(a+b)*sum;
        }
    }
    return total;
}

long long solve(int n) {
    std::vector<short> root(n+1);
    std::vector<int> prime(n+1), divs(256);
    for (int i = 1; i*i <= n; ++i)
        for (int j = i*i; j <= n; j += i*i) root[j] = i;
    for (int i = 2; i <= n; ++i)
        if (prime[i] == 0)
            for (int j = i; j <= n; j += i) prime[j] = i;
    divs[0] = 1;
    long long result = 0;
    for (int x = 1; x*x <= n; ++x) {
        for (int y = x; (long long)x*y*y*y <= (long long)n*n; ++y) {
            int m = root[x*y], h = x*y/(m*m), limit = n/(h*m);
            int length = 1;
            for (int q = h; q > 1; q /= prime[q]) {
                for (int i = 0; i < length; ++i)
                    divs[length+i] = divs[i]*prime[q];
                length *= 2;
            }
            for (int i = 0; i < length; ++i)
                result += tail(x, y, divs[i], h/divs[i], limit);
        }
    }
    return result;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
