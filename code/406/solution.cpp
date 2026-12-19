#include <cstdlib>
#include <cmath>
#include <cstdio>
#include <vector>

struct Path {
    int u, v;
    long long ways;
};

double cost(long long n, int a, int b) {
    std::vector<Path> paths{{0, 0, 1}};
    int i = 0, j = 0;
    long long capacity = 1;
    while (capacity < n) {
        Path left = paths[i], right = paths[j];
        long long p = left.u + 1 - right.u, q = right.v + 1 - left.v;
        long long x = p * std::abs(p) * a, y = q * std::abs(q) * b;
        if (x <= y) {
            ++i;
            long long ways = left.ways;
            if (x == y) {
                ++j;
                ways += right.ways;
            }
            paths.push_back({left.u + 1, left.v, ways});
            capacity += ways;
        } else {
            ++j;
            paths.push_back({right.u, right.v + 1, right.ways});
            capacity += right.ways;
        }
    }
    Path last = paths.back();
    return last.u * std::sqrt(a) + last.v * std::sqrt(b);
}

int main() {
    double answer = 0;
    int f = 1, g = 1;
    for (int k = 1; k <= 30; ++k) {
        answer += cost(1000000000000LL, k, f);
        int next = f + g;
        f = g;
        g = next;
    }
    std::printf("%.8f\n", answer);
}
