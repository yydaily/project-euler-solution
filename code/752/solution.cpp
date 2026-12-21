#include <iostream>
#include <vector>

bool identity(long long e, long long m) {
    long long x = 1, y = 0, a = 1, b = 1;
    while (e > 0) {
        if (e % 2 == 1) {
            long long t = (x*a + 7*y*b) % m;
            y = (x*b + y*a) % m;
            x = t;
        }
        long long t = (a*a + 7*b*b) % m;
        b = 2*a*b % m;
        a = t;
        e /= 2;
    }
    return x == 1 && y == 0;
}

long long gcd(long long a, long long b) {
    return b == 0 ? a : gcd(b, a % b);
}

long long solve(int n) {
    std::vector<int> factor(n+2);
    std::vector<long long> order(n+1);
    for (int i = 2; i <= n+1; ++i) factor[i] = i;
    for (int p = 2; p*p <= n+1; ++p)
        if (factor[p] == p)
            for (int j = p*p; j <= n+1; j += p) factor[j] = p;

    long long total = 0;
    for (int x = 5; x <= n; x += 2) {
        if (x % 3 == 0) continue;
        int p = factor[x];
        long long e;
        if (p == x) {
            e = p == 7 ? 7 : (long long)p*p - 1;
            if (p != 7) {
                for (int side = p-1; side <= p+1; side += 2) {
                    int v = side;
                    while (v > 1) {
                        int q = factor[v];
                        while (v % q == 0) v /= q;
                        while (e % q == 0 && identity(e/q, p)) e /= q;
                    }
                }
            }
        } else {
            int t = x;
            while (t % p == 0) t /= p;
            if (t == 1) {
                e = order[x/p];
                if (!identity(e, x)) e *= p;
            } else {
                long long a = order[t], b = order[x/t];
                e = a / gcd(a, b) * b;
            }
        }
        order[x] = e;
        total += e;
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
