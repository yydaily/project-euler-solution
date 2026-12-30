#include <iostream>
#include <vector>

const long long MOD = 1000000007;
using Row = std::vector<long long>;
int advance(int mask, int copies) {
    int result = 0;
    for (int state = 0; state < 18; ++state) {
        if ((mask & (1 << state)) == 0) continue;
        int a = state/6, b = state/2%3, used = state%2;
        for (int pair = 0; pair <= 1-used; ++pair) {
            int left = copies-a-b-2*pair;
            if (left >= 0) result |= 1 << (6*b+2*(left%3)+used+pair);
        }
    }
    return result;
}

Row oneSuit(int n, int m) {
    std::vector<int> masks{1};

    std::vector<std::vector<int>> moves;
    for (int i = 0; i < int(masks.size()); ++i) {
        std::vector<int> row(5);
        for (int c = 0; c <= 4; ++c) {
            int dest = advance(masks[i], c);
            if (dest == 0) {
                row[c] = -1;
                continue;
            }
            int j = 0;
            while (j < int(masks.size()) && masks[j] != dest) ++j;
            if (j == int(masks.size())) masks.push_back(dest);
            row[c] = j;
        }
        moves.push_back(row);
    }
    int size = masks.size();
    std::vector<Row> dp(size, Row(m+1));
    Row ans(m+1), inv(m+1);
    int lo = n <= 2*m ? n : m, hi = n <= 2*m ? n : 2*m;
    inv[1] = 1;
    for (int i = 2; i <= m; ++i) inv[i] = MOD-MOD/i*inv[(int)(MOD%i)]%MOD;
    dp[0][0] = 1;
    for (int len = 1; len <= hi; ++len) {
        std::vector<Row> next(size, Row(m+1));
        for (int i = 0; i < size; ++i)
            for (int c = 0; c <= 4; ++c) {
                int j = moves[i][c];
                if (j < 0) continue;
                for (int k = c; k <= m; ++k)
                    next[j][k] = (next[j][k]+dp[i][k-c]) % MOD;
            }
        dp.swap(next);
        if (len < lo) continue;
        // This sample has the same Lagrange weight for every tile count.
        long long weight = 1;
        for (int j = lo; j <= hi; ++j) {
            if (j == len) continue;
            long long factor = j < len ? inv[len-j] : MOD-inv[j-len];
            weight = weight*(n-j)%MOD*factor%MOD;
        }
        for (int i = 0; i < size; ++i)
            if ((masks[i] & 3) != 0)
                for (int k = 0; k <= m; ++k)
                    ans[k] = (ans[k]+weight*dp[i][k])%MOD;
    }
    return ans;
}

Row multiply(Row a, Row b) {
    int size = a.size();
    Row out(size);
    for (int i = 0; i < size; ++i)
        for (int j = 0; j <= i; ++j)
            out[i] = (out[i]+a[j]*b[i-j]) % MOD;
    return out;
}

long long solve(int n, int suits, int t) {
    Row counts = oneSuit(n, 3*t+2);
    Row base(t+1), result(t+1);
    for (int i = 0; i <= t; ++i) {
        base[i] = counts[3*i];
        result[i] = counts[3*i+2];
    }
    for (int e = suits-1; e > 0; e /= 2) {
        if (e%2 == 1) result = multiply(result, base);
        base = multiply(base, base);
    }
    return suits*result[t] % MOD;
}

int main() {
    std::cout << solve(100000000, 100000000, 30) << '\n';
}
