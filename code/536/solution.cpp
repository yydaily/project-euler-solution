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


std::vector<int> primes;
std::vector<bool> prime;
int count;

long long search(long long limit, long long a, long long period, int start) {
    // The last factor r satisfies a*r = -3 (mod period).
    long long g = gcd(a, period);
    if (3%g != 0) return 0;
    long long step = period/g, end = std::min(limit/a, a+4);
    long long total = 0, lower = primes[start];
    if (lower <= end) {
        long long u = a/g, v = step, x = 1, y = 0;
        while (v != 0) {
            long long next = x-(u/v)*y, rem = u%v;
            x = y;
            y = next;
            u = v;
            v = rem;
        }
        long long first = lower+((-(3/g)*x-lower)%step+step)%step;
        for (long long r = first; r <= end; r += step)
            if ((a+3)%(r-1) == 0 && prime[(int)r]) total += a*r;
    }
    for (int j = start; j < count; ++j) {
        long long p = primes[j];
        if (p*p > limit/a) break;
        long long next = period/gcd(period, p-1)*(p-1);
        total += search(limit, a*p, next, j+1);
    }
    return total;
}

long long solve(long long n) {
    int size = (int)std::sqrt(n)+10;
    prime.assign(size, true);
    primes.resize(size);

    count = 0;
    for (int p = 2; p < size; ++p) {
        if (!prime[p]) continue;
        primes[count++] = p;
        if ((long long)p*p < size)
            for (int i = p*p; i < size; i += p) prime[i] = false;
    }
    primes[count] = size;
    return 3+search(n, 1, 1, 1); // include 1 and 2 separately
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
