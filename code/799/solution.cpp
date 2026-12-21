#include <iostream>
#include <vector>
#include <array>
#include <cmath>
#include <stdexcept>
#include <utility>

int count(long long k) {
    std::vector<std::pair<long long, long long>> pairs = {{k, 1}};
    long long rest = (k*k+1)/2;
    for (long long p = 5; rest > 1; p += 4) {
        if (p*p > rest) p = rest;
        if (rest%p != 0) continue;
        int e = 0;
        while (rest%p == 0) {
            rest /= p;
            ++e;
        }
        long long a = p, b = k%p;
        while (b > p/b) {
            long long r = a%b;
            a = b;
            b = r;
        }
        long long u = b, v = (long long)std::sqrt(p-b*b);
        if (u*u+v*v != p) throw std::logic_error("Invalid factor");
        if ((k*u+v)%p != 0) v = -v;

        // Replace zero through e copies of u+iv with its conjugate.
        int size = (int)pairs.size();
        for (int i = 0; i < size; ++i) {
            long long x = pairs[i].first, y = pairs[i].second;
            for (int j = 0; j < e; ++j) {
                a = (x*u+y*v)/p;
                b = (y*u-x*v)/p;
                x = a*u+b*v;
                y = b*u-a*v;
                pairs.push_back({x, y});
            }
        }
    }
    int hits = 0;
    for (auto [x,y] : pairs) {
        if (std::abs(x)%6 == 5 && std::abs(y)%6 == 5) ++hits;
    }
    return (hits+1)/2;
}

long long solve(int target) {
    const int cutoff = 10000, block = 200000;
    std::vector<std::array<int,3>> primes;
    for (int p = 5; p < cutoff; p += 4) {
        bool prime = true;
        for (int d = 3; d*d <= p; d += 2) {
            if (p%d == 0) prime = false;
        }
        if (!prime) continue;
        int r = 1;
        while ((r*r+1)%p != 0) ++r;
        int inv = p%6 == 5 ? (p+1)/6 : (5*p+1)/6;
        primes.push_back({p, (1+r)*inv%p, (p+1-r)*inv%p});
    }

    std::vector<long long> rest(block);
    std::vector<int> ways(block);
    for (int start = 1; ; start += block) {
        for (int i = 0; i < block; ++i) {
            long long k = 6*(start+i)-1;
            rest[i] = (k*k+1)/2;
            ways[i] = 1;
        }
        for (auto [p,r,s] : primes) {
            for (int root : {r,s}) {
                for (int i = (root+p-start%p)%p; i < block; i += p) {
                    long long z = rest[i]/p;
                    int factor = 2;
                    while (z%p == 0) {
                        z /= p;
                        ++factor;
                    }
                    ways[i] *= factor;
                    rest[i] = z;
                }
            }
        }
        for (int i = 0; i < block; ++i) {
            int bound = ways[i];
            for (long long z = rest[i]; z >= cutoff; z /= cutoff) bound *= 2;
            long long n = start+i;
            if (bound > 2*target && count(6*n-1) > target) return n*(3*n-1)/2;
        }
    }
}

int main() {
    std::cout << solve(100) << '\n';
}
