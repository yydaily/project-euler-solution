#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

int gcd(int a, int b) {
    while (b != 0) {
        int r = a % b;
        a = b;
        b = r;
    }
    return a;
}

void ladders(int limit, vector<int>& offsets, vector<int>* heights) {
    for (int m = 2; m * m < limit; ++m) {
        for (int n = 1 + m % 2; n < m; n += 2) {
            int c = m * m + n * n;
            if (c >= limit)
                break;
            if (gcd(m, n) != 1)
                continue;
            int a = m * m - n * n, b = 2 * m * n;
            for (int k = 1; k * c < limit; ++k) {
                int x = k * a, y = k * b;
                if (heights == nullptr) {
                    ++offsets[x];
                    ++offsets[y];
                } else {
                    (*heights)[--offsets[x]] = y;
                    (*heights)[--offsets[y]] = x;
                }
            }
        }
    }
}

i64 count(int limit) {
    // Count both orientations and reserve one contiguous range per width.
    vector<int> offsets(limit + 1);
    ladders(limit, offsets, nullptr);
    for (int w = 1; w <= limit; ++w) offsets[w] += offsets[w - 1];
    vector<int> heights(offsets[limit]);
    ladders(limit, offsets, &heights);

    // The descending cursors now mark the beginnings of the groups.
    i64 result = 0;
    for (int w = 1; w < limit; ++w) {
        for (int i = offsets[w]; i < offsets[w + 1]; ++i) {
            i64 a = heights[i];
            for (int j = offsets[w]; j < i; ++j) {
                i64 b = heights[j];
                if (a * b % (a + b) == 0)
                    ++result;
            }
        }
    }
    return result;
}

int main() {
    cout << count(1000000) << '\n';
}
