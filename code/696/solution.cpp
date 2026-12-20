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
    std::vector<Row> dp(size, Row(m+1)), sample(m+1, Row(m+1));
    dp[0][0] = 1;
    for (int len = 1; len <= 2*m; ++len) {
        std::vector<Row> next(size, Row(m+1));
        for (int i = 0; i < size; ++i)
            for (int c = 0; c <= 4; ++c) {
                int j = moves[i][c];
                if (j < 0) continue;
                for (int k = c; k <= m; ++k)
                    next[j][k] = (next[j][k]+dp[i][k-c]) % MOD;
            }
        dp.swap(next);
        if (len < m && len != n) continue;
        int index = len < m ? 0 : len-m;
        for (int i = 0; i < size; ++i)
            if ((masks[i] & 3) != 0)
                for (int k = 0; k <= m; ++k)
                    sample[index][k] = (sample[index][k]+dp[i][k]) % MOD;
        if (len == n) return sample[index];
    }

    // Newton interpolation from lengths m through 2m.
    Row ans(m+1), inv(m+2);
    inv[1] = 1;
    for (int i = 2; i <= m+1; ++i) inv[i] = MOD-MOD/i*inv[(int)(MOD%i)]%MOD;
    long long weight = 1;
    for (int j = 0; j <= m; ++j) {
        for (int k = 0; k <= m; ++k)
            ans[k] = (ans[k]+weight*sample[0][k]) % MOD;
        for (int i = 0; i < m-j; ++i)
            for (int k = 0; k <= m; ++k)
                sample[i][k] = (sample[i+1][k]-sample[i][k]+MOD) % MOD;
        weight = weight*(n-m-j)%MOD*inv[j+1]%MOD;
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
