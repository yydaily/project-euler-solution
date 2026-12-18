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

i64 count(int limit) {
    vector<vector<int>> heights(limit);
    for (int m = 2; m * m < limit; ++m) {
        for (int n = 1 + m % 2; n < m; n += 2) {
            int c = m * m + n * n;
            if (c >= limit)
                break;
            if (gcd(m, n) != 1)
                continue;
            int a = m * m - n * n, b = 2 * m * n;
            for (int k = 1; k * c < limit; ++k) {
                heights[k * a].push_back(k * b);
                heights[k * b].push_back(k * a);
            }
        }
    }

    i64 result = 0;
    for (const auto& group : heights) {
        int size = group.size();
        for (int i = 0; i < size; ++i) {
            i64 a = group[i];
            for (int j = 0; j < i; ++j) {
                i64 b = group[j];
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
