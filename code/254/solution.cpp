#include <iostream>
#include <array>

long long smallest(int sum) {
    long long value = sum % 9;
    for (int j = 0; j < sum / 9; ++j) value = 10 * value + 9;
    return value;
}

// Move one unit to the left, then minimize the suffix.
long long nextSum(long long y, long long skipTo = 0) {
    long long place = 1;
    int suffix = 0;
    do {
        suffix += (int) (y % 10);
        place *= 10;
        y /= 10;
        // Skip a whole decimal block only if it ends before skipTo.
    } while (suffix == 0 || y % 10 == 9 || (y / 10 + 1) * (10 * place) <= skipTo);
    return (y + 1) * place + smallest(suffix - 1);
}

bool better(const std::array<long long, 10>& a, const std::array<long long, 10>& b) {
    if (a[0] != b[0]) return a[0] < b[0];
    for (int i = 1; i <= 9; ++i) {
        if (a[i] != b[i]) return a[i] > b[i];
    }
    return false;
}

long long sg(int sum) {
    long long y = smallest(sum);
    std::array<long long, 10> best{};
    best[0] = y / 362880 + 37;
    while (y <= best[0] * 362880) {
        std::array<long long, 10> counts{};
        long long rest = y, fact = 362880, skipTo = 0;
        for (int i = 9; i > 0; --i) {
            counts[i] = rest / fact;
            counts[0] += counts[i];  // Total length.
            rest %= fact;
            if (counts[0] > best[0] || (counts[0] == best[0] && rest != 0)) {
                // Higher counts cannot change before the next (i+1)! multiple.
                long long block = fact * (i + 1);
                skipTo = (y / block + 1) * block;
                break;
            }
            fact /= i;
        }
        if (skipTo == 0 && better(counts, best)) best = counts;
        y = nextSum(y, skipTo);
    }
    long long result = 0;
    for (int i = 1; i <= 9; ++i) result += i * best[i];
    return result;
}

int main() {
    long long total = 0;
    for (int i = 1; i <= 150; ++i) total += sg(i);
    std::cout << total << '\n';
}
