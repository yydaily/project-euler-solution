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
    int first = 0, last = k-1;
    for (int j = 0; j < k-1; ++j) {
        long long cut = (j+1)*width;
        if (hi[k-1][j] <= cut) first = j+1;
        else if (lo[k-1][j] >= cut) last = std::min(last, j);
        if (first > last) return;
    }
    for (int j = 0; j < first; ++j) {
        lo[k][j] = lo[k-1][j];
        hi[k][j] = std::min(hi[k-1][j], (j+1)*width);
    }
    lo[k][first] = first*width;
    hi[k][first] = (first+1)*width;
    for (int j = first; j < k-1; ++j) {
        lo[k][j+1] = std::max(lo[k-1][j], (j+1)*width);
        hi[k][j+1] = hi[k-1][j];
    }
    search(k+1);
    // Moving the insertion one slot only changes two intervals.
    for (int pos = first; pos < last; ++pos) {
        long long cut = (pos+1)*width;
        lo[k][pos] = lo[k-1][pos];
        hi[k][pos] = cut;
        lo[k][pos+1] = cut;
        hi[k][pos+1] = cut+width;
        search(k+1);
    }
}

double solve() {
    unit = 1;
    for (int k = 1; k <= N; ++k) unit *= k;
    best = N*unit;
    search(1);
    return (double)best/unit;
}

int main() {
    std::cout << std::fixed << std::setprecision(12) << solve() << '\n';
}
