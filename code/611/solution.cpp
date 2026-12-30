#include <iostream>
#include <vector>
#include <cmath>

long long solve(long long n) {
    int root = (int)std::sqrt(n);
    std::vector<int> one(root+1), three(root+1), active(root);
    std::vector<long long> high1(root+1), high3(root+1);

    for (int i = 1; i <= root; ++i) {
        active[i-1] = i;
        one[i] = (i-1)/4;
        three[i] = (i+1)/4;
        high1[i] = (n/i-1)/4;
        high3[i] = (n/i+1)/4;
    }
    // Final high denominators are squares or twice squares.
    for (int p = 3; p <= root; p += 2) {
        long long a = one[p-1], b = three[p-1], square = (long long)p*p;
        if (one[p] == a && three[p] == b) continue;
        bool flip = p%4 == 3;
        int keep = 0;
        long long end = n/square;
        for (int i : active) {
            if (i > end) break;
            bool odd = false;
            for (int v = i; v%p == 0; v /= p) odd = !odd;
            if (odd) continue;
            active[keep++] = i;
            long long j = (long long)i*p;
            long long u = (j <= root ? high1[(int)j] : one[(int)(n/j)]) - a;
            long long v = (j <= root ? high3[(int)j] : three[(int)(n/j)]) - b;
            high1[i] -= flip ? v : u;
            high3[i] -= flip ? u : v;
        }
        active.resize(keep);
        for (int i = root; i >= square; --i) {
            long long u = one[i/p]-a, v = three[i/p]-b;
            one[i] -= flip ? v : u;
            three[i] -= flip ? u : v;
        }
    }

    std::vector<unsigned char> parity(root+1);
    long long total = 0;
    for (int p = 5; p <= root; p += 4) {
        if (one[p] == one[p-1]) continue;
        for (long long power = p; power <= root; power *= p)
            for (int j = (int)power; j <= root; j += (int)power) parity[j] ^= 1;

        // Correct the contributions of odd exponents above one.
        int sign = -1;
        long long square = (long long)p*p;
        for (long long power = square*p; power <= n; power *= square) {
            for (int scale = 1; scale <= 2; ++scale)
                total += sign*(long long)std::sqrt(n/(scale*power));
            sign = -sign;
            if (power > n/square) break;
        }
    }
    for (int scale = 1; scale <= 2; ++scale) {
        for (long long m = 1; scale*m*m <= n; ++m) {
            long long j = scale*m*m;
            total += parity[(int)m];
            total += j <= root ? high1[(int)j] : one[(int)(n/j)];
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
