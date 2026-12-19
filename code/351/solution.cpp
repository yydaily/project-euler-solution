#include <iostream>
#include <unordered_map>

using namespace std;
using i64 = long long;

unordered_map<int, i64> memo;

i64 visible(int n) {
    if (memo.count(n)) return memo[n];
    i64 total = 1LL * n * (n + 1) / 2;
    for (int left = 2; left <= n; ) {
        int q = n / left;
        int right = n / q;
        total -= (right - left + 1) * visible(q);
        left = right + 1;
    }
    return memo[n] = total;
}

i64 hidden(int n) {
    return 6 * (1LL * n * (n + 1) / 2 - visible(n));
}

int main() {
    cout << hidden(100000000) << '\n';
}
