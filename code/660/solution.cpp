#include <iostream>
#include <vector>
#include <algorithm>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long power(int b, int k) {
    long long p = 1;
    for (int i = 0; i < k; ++i) p *= b;
    return p;
}

bool uniqueDigits(long long a, long long b, long long c, int base) {
    int bits = 0;
    for (long long x : {a, b, c}) {
        while (x != 0) {
            int bit = 1 << (x%base);
            if (bits & bit) return false;
            bits |= bit;
            x /= base;
        }
    }
    return true;
}

long long scan(int base, long long ua, long long ub, long long uc) {
    int q = base-1;
    std::vector<long long> steps(q);
    for (int r = 0; r < q; ++r) steps[r] = q/gcd(r, q);
    long long total = 0;
    for (long long m = 2; m*m < uc && m < ua; ++m) {
        for (long long edge = 1; edge <= m/2; ++edge) {
            if (edge*(2*m-edge) >= ua) break;
            for (int side = 0; side < (2*edge == m ? 1 : 2); ++side) {
                long long v = side == 0 ? edge : m-edge;
                if ((m-v)%3 == 0) continue;
                long long x = m*m-v*v, y = 2*m*v+v*v, c = m*m+m*v+v*v;
                long long a = std::min(x,y), b = std::max(x,y);
                if (a >= ua || b >= ub || c >= uc) continue;
                long long hi = std::min((ua-1)/a, std::min((ub-1)/b, (uc-1)/c));
                long long lo = 1+std::max((ua/base-1)/a, std::max((ub/base-1)/b, (uc/base-1)/c));
                if (lo > hi) continue;
                long long step = steps[(int)((a+b+c)%q)];
                if (base%2 == 1 && step%2 == 1) continue;
                long long offset = base%2 == 1 ? step/2 : 0;
                lo += (offset+step-lo%step)%step;
                if (lo > hi || gcd(m,v) != 1) continue;
                for (long long t = lo; t <= hi; t += step) {
                    if (uniqueDigits(t*a, t*b, t*c, base)) total += t*c;
                }
            }
        }
    }
    return total;
}

long long solve() {
    long long total = 0;
    for (int b = 9; b <= 18; ++b) {
        for (int k = (b+2)/3; k <= (b+2)/2; ++k) {
            for (int j = k-1; j <= k; ++j) {
                int i = b-j-k;
                if (i >= 1 && i <= j) total += scan(b, power(b,i), power(b,j), power(b,k));
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
