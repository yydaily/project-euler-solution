#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

const long long MOD = 1000000000;
long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


int magnitude(int v) {
    return v < 0 ? -v : v;
}

long long content(int a, int b, int c) {
    return gcd(gcd(magnitude(a), magnitude(b)), magnitude(c));
}

long long contribution(int n, int w, int x, int y, int z, int length) {
    int s = w*w+x*x;
    long long total = 0;
    int a = 2*s-length, b = 2*(x*y-w*z), c = 2*(x*z+w*y);
    int d = 2*(x*y+w*z), e = 2*(w*w+y*y)-length, f = 2*(y*z-w*x);
    int g = 2*(x*z-w*y), h = 2*(y*z+w*x), i = 2*(w*w+z*z)-length;
    int u = magnitude(a)+magnitude(b)+magnitude(c);
    int v = magnitude(d)+magnitude(e)+magnitude(f);
    int t = magnitude(g)+magnitude(h)+magnitude(i);
    int copies = n/std::max(u, std::max(v, t));
    if (copies == 0) return 0;
    long long edgeSum = content(a, d, g)+content(b, e, h)+content(c, f, i);
    for (int k = 1; k <= copies; ++k) {
        long long side = k*length;
        long long points = side*side*side + (side+1)*k*edgeSum + 1;
        long long ways = (long long)(n+1-k*u)*(n+1-k*v)*(n+1-k*t);
        total = (total + (ways%MOD)*(points%MOD))%MOD;
    }
    return total;
}

long long solve(int n) {
    long long total = 0;
    int bound = (int)std::sqrt(n);
    for (int w = 0; w <= bound; ++w) {
        for (int x = (w+1)%2; x <= bound; x += 2) {
            for (int y = x; y <= bound; y += 2) {
                int s = w*w+x*x+y*y;
                if (s+y*y > n) break;
                long long common = content(w, x, y);
                for (int z = y; z <= bound; z += 2) {
                    int length = s+z*z;
                    if (length > n) break;
                    if (gcd(common, z) != 1) continue;

                    // Proper signed permutations preserve the contribution.
                    int weight = x == z ? 1 : (x == y || y == z ? 3 : 6);
                    if (x > 0) weight *= 2;
                    if (y > 0) weight *= 2;
                    if (z > 0) weight *= 2;
                    long long value = contribution(n, w, x, y, z, length);
                    if (w == 0) {
                        weight /= 2;
                    } else if (0 < x && x < y && y < z) {
                        weight /= 2;
                        value += contribution(n, w, x, y, -z, length);
                    }
                    total = (total + weight*value)%MOD;
                }
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(5000) << '\n';
}
