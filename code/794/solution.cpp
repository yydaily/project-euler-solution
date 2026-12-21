#include <iostream>
#include <iomanip>
#include <algorithm>

constexpr int N = 17;
long long lo[N+1][N], hi[N+1][N];
long long unit = 1, best;

void search(int k) {
    if (k > N) {
        long long sum = 0;
        for (int i = 0; i < N; ++i) sum += lo[N][i];
        best = std::min(best, sum);
        return;
    }
    long long width = unit/k;
    for (int pos = 0; pos < k; ++pos) {
        int i = 0;
        for (; i < k; ++i) {
            int j = i < pos ? i : i-1;
            long long left = i == pos ? 0 : lo[k-1][j];
            long long right = i == pos ? unit : hi[k-1][j];
            lo[k][i] = std::max(left, i*width);
            hi[k][i] = std::min(right, (i+1)*width);
            if (lo[k][i] >= hi[k][i]) break;
        }
        if (i == k) search(k+1);
    }
}

double solve() {
    for (int k = 1; k <= N; ++k) unit *= k;
    best = N*unit;
    search(1);
    return (double)best/unit;
}

int main() {
    std::cout << std::fixed << std::setprecision(12) << solve() << '\n';
}
