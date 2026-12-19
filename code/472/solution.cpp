#include <algorithm>
#include <array>
#include <cstdio>
#include <vector>

constexpr long long MOD = 100000000;

static long long triangle(long long t) {
    if (t < 0) return 0;
    return ((t+1)%(2*MOD))*((t+2)%(2*MOD))/2%MOD;
}

static long long rectangle(long long a, long long b, long long c, long long d, long long t) {
    return triangle(t-a-c)-triangle(t-b-1-c)
         - triangle(t-a-d-1)+triangle(t-b-d-2);
}

static long long overlap(long long a, long long b, long long c, long long d) {
    return std::max(0LL, std::min(b,d)-std::max(a,c)+1);
}

static long long solve(long long n) {
    // Each piece holds lower bound, upper bound, slope and intercept.
    std::vector<std::array<long long, 4>> pieces;
    pieces.push_back({0, 1, 0, 0});
    long long total = n == 1 ? 1 : 3;
    for (long long p = 1; 2*p < n; p *= 2) {
        pieces.push_back({2*p, 3*p-1, 0, p});
        pieces.push_back({3*p, 4*p-1, 1, -2*p});
        for (auto q : pieces) {
            long long low = 2*p+q[0], high = std::min(n-1, 2*p+q[1]);
            if (q[0] >= 2*p || low > high) break;
            long long s = q[2];
            for (auto x : pieces) {
                long long a = x[0], b = x[1];
                for (auto y : pieces) {
                    long long c = y[0], d = y[1];
                    if (a+c > high) break;
                    if (b+d < low) continue;
                    // Match the optimum p + h(x+y-2p).
                    long long delta = (p+q[3]-2*p*s-x[3]-y[3])*(1-2*s);
                    if (x[2] == s && y[2] == s) {
                        if (delta == 0)
                            total += rectangle(a,b,c,d,high)-rectangle(a,b,c,d,low-1);
                    } else if (x[2] == y[2]) {
                        if (low <= delta && delta <= high)
                            total += overlap(a,b,delta-d,delta-c);
                    } else if (x[2] != s && a <= delta && delta <= b) {
                        total += overlap(c,d,low-delta,high-delta);
                    } else if (y[2] != s && c <= delta && delta <= d) {
                        total += overlap(a,b,low-delta,high-delta);
                    }
                }
            }
        }
    }
    return (total%MOD+MOD)%MOD;
}

int main() {
    std::printf("%08lld\n", solve(1000000000000L));
}
