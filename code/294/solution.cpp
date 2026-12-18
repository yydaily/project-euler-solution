#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

const int MOD = 1000000000;

vector<int> joinBlocks(const vector<int>& left, const vector<int>& right, int shift) {
    vector<int> result(24 * 23);
    for (int i = 0; i < 24 * 23; ++i) {
        if (left[i] == 0)
            continue;
        int a = i / 23, base = i % 23 * shift;
        for (int j = 0; j < (24 - a) * 23; ++j) {
            int key = (a + j / 23) * 23 + (base + j) % 23;
            result[key] = (int) ((result[key] + (i64) left[i] * right[j]) % MOD);
        }
    }
    return result;
}

int solve() {
    i64 length = 1;
    for (int i = 0; i < 12; ++i)
        length *= 11;
    vector<int> result(24 * 23), block(24 * 23);
    result[0] = 1;
    for (int d = 0; d <= 9; ++d)
        block[d * 23 + d] = 1;
    int shift = 10;
    while (length > 0) {
        if (length % 2 == 1)
            result = joinBlocks(result, block, shift);
        length /= 2;
        if (length > 0) {
            block = joinBlocks(block, block, shift);
            shift = shift * shift % 23;
        }
    }
    return result[23 * 23];
}

int main() {
    cout << solve() << '\n';
}
