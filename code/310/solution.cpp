#include <iostream>
#include <vector>
#include <cmath>

using namespace std;
using i64 = long long;

i64 losing(int limit) {
    int size = (int) sqrt(limit) + 1;
    vector<int> grundy(limit + 1), seen(size);
    vector<i64> freq(size);
    freq[0] = 1;
    for (int n = 1; n <= limit; ++n) {
        for (int j = 1; j * j <= n; ++j)
            seen[grundy[n - j * j]] = n;
        while (seen[grundy[n]] == n)
            ++grundy[n];
        ++freq[grundy[n]];
    }

    // Burnside's lemma for the six permutations of three heaps.
    i64 ordered = 0;
    for (int x = 0; x < size; ++x)
        for (int y = 0; y < size; ++y)
            if ((x ^ y) < size)
                ordered += freq[x] * freq[y] * freq[x ^ y];
    return (ordered + (3LL * (limit + 1) + 2) * freq[0]) / 6;
}

int main() {
    cout << losing(100000) << '\n';
}
