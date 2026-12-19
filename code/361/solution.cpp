#include <algorithm>
#include <array>
#include <iomanip>
#include <iostream>
#include <map>
#include <numeric>
#include <stdexcept>
#include <string>
#include <vector>

using namespace std;
using i64 = long long;
constexpr i64 MOD = 1'000'000'000;
const string T = "0110100110010110";

// Positions 0..5 cover all six triples. Their two alignments give all 5-bit words.
const auto order = [] {
    array<int, 12> starts{};
    iota(starts.begin(), starts.end(), 0);
    sort(starts.begin(), starts.end(), [](int i, int j) {
        return T.compare(i, 5, T, j, 5) < 0;
    });
    return starts;
}();

// Number of positive terms with at most n bits.
i64 total(i64 n) {
    static map<i64, i64> memo{{0, 0}, {1, 1}, {2, 3}, {3, 6}, {4, 11}};
    if (memo.count(n)) return memo.at(n);
    i64 m = n / 2, w = 1 + 2 * (n % 2);
    return memo[n] = (4 - w) * total(m) + w * total(m + 1) - 4;
}

vector<int> groups(i64 n, const string& prefix) {
    vector<int> starts;
    string previous;
    for (int i : order) {
        string word = T.substr(i, min(n, 5LL));
        if (word == previous || word.compare(0, prefix.size(), prefix) != 0) continue;
        starts.push_back(i);
        previous = word;
    }
    return starts;
}

// A group is determined by the prefix of its parent and the start parity.
i64 groupSize(i64 n, int i) {
    if (n <= 4) return 1;
    static map<pair<i64, int>, i64> memo;
    i64 m = (n + i % 2 + 1) / 2;
    auto key = make_pair(m, i / 2);
    if (memo.count(key)) return memo.at(key);
    i64 size = 0;
    for (int j : groups(m, T.substr(i / 2, 3))) size += groupSize(m, j);
    return memo[key] = size;
}

// Find an occurrence of the word at the given one-based lexicographic rank.
i64 locate(i64 n, const string& prefix, i64 rank) {
    for (int i : groups(n, prefix)) {
        i64 size = groupSize(n, i);
        if (rank <= size) {
            if (n <= 4) return i;
            i64 parent = locate((n + i % 2 + 1) / 2, T.substr(i / 2, 3), rank);
            return 2 * parent + i % 2;
        }
        rank -= size;
    }
    throw out_of_range("invalid rank");
}

// Evaluate the first n blocks, combining pairs via 0 -> 01 and 1 -> 10.
i64 first(i64 n, i64 zero = 0, i64 one = 1, i64 shift = 2) {
    if (n == 0) return 0;
    i64 m = n / 2;
    i64 value = first(m, (zero * shift + one) % MOD, (one * shift + zero) % MOD,
                      shift * shift % MOD);
    if (n % 2) {
        i64 block = __builtin_parityll(m) ? one : zero;
        value = (value * shift + block) % MOD;
    }
    return value;
}

i64 term(i64 rank) {
    if (rank == 0) return 0;
    i64 lo = 1, hi = 1;
    while (total(hi) < rank) hi *= 2;
    while (lo < hi) {
        i64 mid = (lo + hi) / 2;
        if (total(mid) < rank) lo = mid + 1;
        else hi = mid;
    }
    i64 start = locate(lo, "1", rank - total(lo - 1));
    i64 shift = 1, power = 2;
    for (i64 n = lo; n; n /= 2) {
        if (n % 2) shift = shift * power % MOD;
        power = power * power % MOD;
    }
    return (first(start + lo) + MOD - first(start) * shift % MOD) % MOD;
}

int main() {
    i64 sum = 0, rank = 1;
    for (int k = 1; k <= 18; ++k) {
        rank *= 10;
        sum += term(rank);
    }
    cout << setfill('0') << setw(9) << sum % MOD << '\n';
}
