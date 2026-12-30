#include <iostream>
#include <vector>
#include <utility>
#include <array>
#include <map>

const long long MOD = 998244353;
const int ANY = -1;
using Key = std::array<int,5>;
using Row = std::vector<long long>;
std::map<Key,Row> memo;
long long patterns[124][4] = {};

int reduceMask(int v, int bit) {
    return v == ANY || (v & bit) != 0 ? ANY : v >> 1;
}

long long accepts(int v, int x) {
    return v == ANY || (v & x) != 0 ? 1 : 0;
}

// Each cache entry contains the answers for lengths 1 through len.
const Row& row(int len, int top, int left, int right, int mode) {
    Key key = {len,top,left,right,mode};
    auto it = memo.find(key);
    if (it != memo.end()) return it->second;
    Row result(len+1);
    if (left == 0 || right == 0) return memo.emplace(key, std::move(result)).first->second;
    if (top == 0) {
        result[1] = left == ANY && right == ANY ? 1 : 0;
    } else if (mode == 1) {
        for (int pair = 0; pair < 4; ++pair) {
            int a = reduceMask(left, pair >> 1);
            int b = reduceMask(right, pair & 1);
            const Row& child = row(len,top/2,a,b,0);
            for (int k = 1; k <= len; ++k)
                result[k] = (result[k] + patterns[k][pair]*child[k]) % MOD;
        }
    } else if (top % 2 == 0) {
        const Row& base = row(len,top-1,left,right,0);
        const Row& u = row(len,top-1,left,top,0);
        const Row& v = left == top ? result : row(len,top,top,right,0);
        long long first = accepts(left,top), last = accepts(right,top);
        for (int k = 1; k <= len; ++k) {
            long long total = base[k];
            for (int i = 0; i < k; ++i) {
                int j = k-1-i;
                long long x = i == 0 ? first : u[i];
                long long y = j == 0 ? last : v[j];
                total = (total + x*y) % MOD;
            }
            result[k] = total;
        }
    } else {
        const Row& base = row(len,top,left,right,1);
        const Row& u = row(len,top,left,1,1);
        const Row& v = left == 1 ? result : row(len,top,1,right,0);
        for (int k = 1; k <= len; ++k) {
            long long total = base[k];
            for (int i = 1; i < k; ++i)
                total = (total + u[i]*v[k-i]) % MOD;
            result[k] = total;
        }
    }
    return memo.emplace(key, std::move(result)).first->second;
}

long long dp(int len, int top, int left, int right, int mode) {
    return row(len,top,left,right,mode)[len];
}

long long solve(int n, int bound) {
    patterns[1][0] = patterns[1][3] = 1;
    for (int i = 2; i <= n; ++i) {
        for (int j = 0; j <= 2; j += 2) {
            patterns[i][j] = (patterns[i-1][j]+patterns[i-1][j+1]) % MOD;
            patterns[i][j+1] = patterns[i-1][j];
        }
    }
    return dp(n,bound,ANY,ANY,0);
}

int main() {
    std::cout << solve(123, 123456789) << '\n';
}
