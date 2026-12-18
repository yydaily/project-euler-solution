#include <iostream>
#include <array>

long long smallest(int sum) {
    long long value = sum % 9;
    for (int j = 0; j < sum / 9; ++j) value = 10 * value + 9;
    return value;
}

// Move one unit to the left, then minimize the suffix.
long long nextSum(long long y) {
    long long place = 1;
    int suffix = 0;
    do {
        suffix += (int) (y % 10);
        place *= 10;
        y /= 10;
    } while (suffix == 0 || y % 10 == 9);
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
        long long rest = y, fact = 362880;
        for (int i = 9; i > 0; --i) {
            counts[i] = rest / fact;
            counts[0] += counts[i];  // Total length.
            rest %= fact;
            fact /= i;
        }
        if (better(counts, best)) best = counts;
        y = nextSum(y);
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
