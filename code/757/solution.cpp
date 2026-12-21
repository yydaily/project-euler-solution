#include <iostream>
#include <vector>
#include <algorithm>

long long solve(long long limit) {
    std::vector<long long> start(1), values;


    long long total = 0, edge = 0;
    while (edge * edge < limit) {
        edge += 100000;
        long long high = std::min(edge * edge, limit);
        values.clear();
        for (int i = 1; ; ++i) {
            long long a = (long long)i * (i+1);
            if (a*a > high) break;
            if (i == (int)start.size()) start.push_back(i);
            long long j = start[i];
            while (a*j*(j+1) <= high) {

                values.push_back(a*j*(j+1));
                ++j;
            }
            start[i] = j;
        }
        std::sort(values.begin(), values.end());
        total += std::unique(values.begin(), values.end()) - values.begin();

    }
    return total;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
