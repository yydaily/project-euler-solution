#include <iostream>
#include <vector>
#include <algorithm>
using namespace std;

constexpr int mod = 10000019;

void enumerateDigits(const vector<int>& weights, int i, int end, int r, vector<int>& count) {
    if (i == end) {
        ++count[r];
        return;
    }
    for (int d = 0; d < 10; ++d) {
        enumerateDigits(weights, i+1, end, r, count);
        r += weights[i];
        if (r >= mod) r -= mod;
    }
}

vector<int> histogram(const vector<int>& weights, int begin, int end) {
    int split = min(begin+7, end);
    vector<int> count(mod);
    enumerateDigits(weights, begin, split, 0, count);
    for (int i = split; i < end; ++i) {
        vector<int> next = count;
        int shift = 0;
        for (int d = 1; d < 10; ++d) {
            shift = (shift + weights[i]) % mod;
            // Split the cyclic shift into two sequential reads.
            for (int r = 0; r < shift; ++r) next[r] += count[r+mod-shift];
            for (int r = shift; r < mod; ++r) next[r] += count[r-shift];
        }
        count.swap(next);
    }
    return count;
}

long long divisible(int length) {
    vector<int> ten(length);
    ten[0] = 1;
    for (int i = 1; i < length; ++i) ten[i] = ten[i-1]*10 % mod;
    int half = (length+1)/2, mid = half/2;
    vector<int> weights(half);
    for (int i = 0; i < half; ++i) {
        int j = length-1-i;
        int w = i == j ? ten[i] : (ten[i]+ten[j]) % mod;
        weights[i] = i < mid ? w : (mod-w) % mod;
    }
    auto left = histogram(weights, 0, mid);
    auto right = histogram(weights, mid, half);
    long long total = 0;
    for (int r = 0; r < mod; ++r) total += 1LL * left[r] * right[r];
    return total;
}

int main() {
    // 不足位数的同奇偶回文可以在两端补零，除去两次计入的全零串。
    cout << divisible(31) + divisible(32) - 2 << "\n";
}
