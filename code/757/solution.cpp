#include <iostream>
#include <vector>
#include <algorithm>

long long solve(long long limit) {
    const int width = 2048;
    std::vector<long long> start(1);
    int slots = 0;
    for (long long i = 1; i*(i+1)*i*(i+1) <= limit; ++i) {
        start.push_back(i);
        slots += width/i + 1;
    }
    int size = 1;
    while (size < 2*slots) size *= 2;
    std::vector<long long> table(size);
    long long total = 0;
    for (long long edge = 0; edge*edge < limit; edge += width) {
        long long low = edge*edge;
        long long high = std::min((edge+width)*(edge+width), limit);
        for (long long i = 1; i < (long long)start.size(); ++i) {
            long long a = i*(i+1);
            if (a*a > high) break;
            long long j = start[i];
            while (a*j*(j+1) <= high) {
                long long value = a*j*(j+1);
                int k = ((value >> 2) ^ (value >> 19)) & (size-1);
                // Entries from earlier intervals are empty in this interval.
                while (table[k] > low && table[k] != value) k = (k+1) & (size-1);
                if (table[k] <= low) {
                    table[k] = value;
                    ++total;
                }
                ++j;
            }
            start[i] = j;
        }
    }
    return total;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
