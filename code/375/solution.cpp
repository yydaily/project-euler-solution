#include <algorithm>
#include <iostream>
#include <utility>
#include <vector>
using namespace std;
using i64 = long long;

i64 solve(i64 n) {
    constexpr i64 mod = 50515093, first = 290797LL * 290797 % mod;
    i64 x = first, minimum = x, period = 1, pos = 1;
    while (period < n && (x = x*x % mod) != first) {
        ++period;
        if (x < minimum) {
            minimum = x;
            pos = period;
        }
    }

    // Subtract the global minimum. At a zero the suffix stack resets.
    i64 answer = minimum * (n*(n+1)/2), suffix = 0;
    i64 cycles = (n-pos) / period, tail = (n-pos) % period;
    i64 sum = 0;
    x = first;
    vector<pair<i64, i64>> stack;
    for (i64 i = 1; i <= min(n, pos + period); ++i) {
        i64 value = x - minimum, count = 1;
        while (!stack.empty() && stack.back().first >= value) {
            auto [old, size] = stack.back();
            stack.pop_back();
            suffix -= old * size;
            count += size;
        }
        if (value) {
            stack.emplace_back(value, count);
            suffix += value * count;
        }
        sum += suffix;
        if (i == pos) {
            answer += sum;
            sum = 0;
        }
        if (i == pos + tail) answer += sum;
        x = x*x % mod;
    }
    return answer + cycles * sum;
}

int main() {
    cout << solve(2000000000) << '\n';
}
