#include <iostream>
#include <vector>
#include <algorithm>

const long long MOD = 1000000007;
const long long CAP = 10000000000000000LL;

long long power(long long e) {
    long long base = 10, ans = 1;
    while (e > 0) {
        if (e%2 == 1) ans = ans*base % MOD;
        base = base*base % MOD;
        e /= 2;
    }
    return ans;
}

// Saturate above the largest requested rank before multiplying.
long long ways(long long len, long long h) {
    if (h > 9*len) return 0;
    h = std::min(h, 9*len-h);
    if (h > 10) {
        long long total = 0;
        for (int d = 0; d <= 9; ++d) {
            total += ways(len-1, h-d);
            if (total >= CAP) return CAP;
        }
        return total;
    }
    long long count = 1;
    for (long long i = 1; i <= h; ++i) {
        if (count > 2*CAP*i/(len+i-1)) return CAP;
        count = count*(len+i-1)/i;
    }
    return h == 10 ? count-len : count;
}

long long firstTwo(long long len, long long p) {
    // Number of deficit-two strings with a non-nine in the first p places.
    long long b = 2*len+1-p;
    if (p > 2*CAP/b) return CAP;
    return p*b/2;
}

long long selectNumber(long long target, long long rank) {
    long long len = (target+8)/9, h = 9*len-target;
    while (ways(len, h) < rank) {
        ++len;
        h += 9;
    }
    long long ans = power(len)-1;
    while (h > 0) {
        if (h == 1) {
            ans -= power(len-rank);
            break;
        }
        if (h == 2) {
            long long lo = 0, hi = len;
            while (lo+1 < hi) {
                long long mid = (lo+hi)/2;
                if (firstTwo(len, mid) < rank) lo = mid;
                else hi = mid;
            }
            rank -= firstTwo(len, lo);
            len -= lo;
        }
        --len;
        for (long long d = h < 9 ? h : 9; d > 0; --d) {
            long long count = ways(len, h-d);
            if (rank <= count) {
                ans -= d*power(len);
                h -= d;
                break;
            }
            rank -= count;
        }
    }
    return (ans%MOD+MOD)%MOD;
}

long long solve(int n) {
    long long ans = 0;
    for (long long i = 1; i <= n; ++i) ans += selectNumber(i*i*i, i*i*i*i);
    return ans % MOD;
}

int main() {
    std::cout << solve(10000) << '\n';
}
