#include <iostream>
#include <array>
#include <algorithm>
const int choose[] = {1, 4, 6, 4, 1};

int run(int length, int copies) {
    return length >= 3 ? length*copies : 0;
}

int saving(int v) {
    return std::max(0, v) + std::max(0, v-2) + std::max(0, v-4) + std::max(0, v-6);
}

// From rank ten onward, each additional card makes exactly f[5] new fifteens.
long long finish(int ranks, int gap, int length, int copies, int cost) {
    int points = run(length, copies);
    if (ranks == 0) return gap + points == 0 ? 1 : 0;
    if (gap + points > ranks*saving(-cost)) return 0;
    long long total = finish(ranks-1, gap+points, 0, 1, cost);
    for (int x = 1; x <= 4; ++x)
        total += choose[x] * finish(ranks-1, gap+x*(x-1+cost), length+1, copies*x, cost);
    return total;
}

long long visit(int r, int gap, int length, int copies, const std::array<int, 16>& f) {
    if (r == 10) return finish(4, gap+2*f[15], length, copies, 2*f[5]-10);
    int points = run(length, copies);
    int remaining = 4*saving(10-2*f[5]);
    for (int j = r; j <= 9; ++j) remaining += saving(j);
    if (gap + points + 2*f[15] > remaining) return 0;

    long long total = visit(r+1, gap+points, 0, 1, f);
    auto next = f;
    for (int x = 1; x <= 4; ++x) {
        for (int s = 15; s >= r; --s) next[s] += next[s-r];
        total += choose[x] * visit(r+1, gap+x*(x-1-r), length+1, copies*x, next);
    }
    return total;
}

long long solve() {
    std::array<int, 16> freq = {1};
    return visit(1, 0, 0, 1, freq) - 1;
}

int main() {
    std::cout << solve() << '\n';
}
