#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

int digitSum(int value) {
    int sum = 0;
    while (value > 0) {
        sum += value % 10;
        value /= 10;
    }
    return sum;
}

i64 count(int length) {
    const int offset = 9 * length;
    vector<vector<i64>> dp(137, vector<i64>(2 * offset + 1));
    dp[0][offset] = 1;
    for (int i = 0; i < length; ++i) {
        vector<vector<i64>> next(137, vector<i64>(2 * offset + 1));
        for (int carry = 0; carry < 137; ++carry) {
            for (int d = 0; d < 10; ++d) {
                int value = 137 * d + carry;
                int delta = d - value % 10;
                for (int j = offset - 9 * i; j <= offset + 9 * i; ++j)
                    next[value / 10][j + delta] += dp[carry][j];
            }
        }
        dp.swap(next);
    }
    i64 total = 0;
    for (int carry = 0; carry < 137; ++carry) {
        int sum = digitSum(carry);
        if (sum <= offset) total += dp[carry][offset + sum];
    }
    return total;
}

int main() {
    cout << count(18) << '\n';
}
