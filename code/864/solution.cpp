#include <iostream>
#include <algorithm>
#include <cmath>
#include <vector>
using Int = long long;
const int cut = 25000000;

Int inverse(Int a, Int n) {
    Int x = 1, y = 0, b = n;
    while (b > 0) {
        Int q = a/b, r = a-q*b, t = x-q*y;
        a = b;
        b = r;
        x = y;
        y = t;
    }
    return (x+n)%n;
}

// The denominator is odd and every prime factor is 1 modulo 4.
int mobius(Int x) {
    int sign = 1;
    for (Int p = 5; p*p <= x; p += 4) {
        if (x%p != 0) continue;
        x /= p;
        if (x%p == 0) return 0;
        sign = -sign;
    }
    return x > 1 ? -sign : sign;
}

Int solve(Int n) {
    int side = (int)(n/cut+1), bound = side*side;
    int size = std::max(cut,bound);
    // Odd numbers only. 2 means unvisited, -2 means a prime factor 3 mod 4.
    int slots = (size+1)/2;
    std::vector<signed char> mu(slots, 2);
    mu[0] = 1;
    for (int p = 3; p <= size; p += 2) {
        if (mu[p/2] != 2) continue;
        if (p%4 == 3) {
            for (int i = p/2; i < slots; i += p) mu[i] = -2;
        } else {
            for (int i = p/2; i < slots; i += p)
                if (mu[i] != -2) mu[i] = (mu[i] == 2 ? -1 : -mu[i]);
            if (p <= size/p)
                for (int i = p*p/2; i < slots; i += p*p)
                    if (mu[i] != -2) mu[i] = 0;
        }
    }

    Int total = n;
    for (int u = 2; u*u < cut; ++u) {
        for (int v = 1+u%2; v < u; v += 2) {
            int d = u*u+v*v;
            if (d > cut) break;
            if (mu[d/2] == 0 || mu[d/2] == -2) continue;
            Int r = v*inverse(u,d)%d;
            Int h = (r*r+1)/d*r%d;
            Int root = r+d*((h+h%2*d)/2);
            Int square = (Int)d*d;
            Int hits = 2*(n/square), rem = n%square;
            if (root <= rem) ++hits;
            if (square-root <= rem) ++hits;
            total += mu[d/2]*hits;
        }
    }

    // Convergents of sqrt(m) with norm -1.
    for (int m = 2; m <= bound; ++m) {
        if (m%4 == 0 || mu[m%2 == 1 ? m/2 : m/4] == -2) continue;
        int s = (int)std::sqrt(m);
        if (s*s == m) continue;
        int a = s, b = 0, c = 1;
        Int x0 = 1, x = s, y0 = 0, y = 1;
        bool negative = true;
        while (x <= n) {
            b = c*a-b;
            c = (m-b*b)/c;
            if (c == 1 && negative && y > cut) total += mobius(y);
            a = (s+b)/c;
            Int nx = a*x+x0, ny = a*y+y0;
            x0 = x;
            x = nx;
            y0 = y;
            y = ny;
            negative = !negative;
        }
    }
    return total;
}

int main() {
    std::cout << solve(123567101113) << '\n';
}
