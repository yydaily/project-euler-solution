#include <iostream>
#include <vector>
#include <algorithm>

long long search(int d, int slots, const std::vector<long long>& power,
                   long long total, int digits, long long code, long long limit,
                   long long units = 0) {
    // The selected digits are all at least d+1.
    if (total + slots*power[d] + 1 < (d+1)*units) return 0;
    long long answer = 0;
    if (d == 1) {
        long long delta = (total - digits) % 9;
        if (delta != 1 && delta != 8) return 0;
        long long candidate = total + (delta == 8 ? 1 : -1);
        for (int ones = 0; ones <= slots; ++ones) {
            long long n = candidate + ones;
            if (n >= limit) break;
            long long mask = 0;
            for (long long v = n; v > 0; v /= 10) {
                int digit = (int) (v % 10);
                if (digit > 0) mask += 1LL << (5 * digit);
            }
            if (mask == code + 32 * ones) answer += n;
        }
        return answer;
    }
    for (int used = 0; used <= slots && total <= limit; ++used) {
        answer += search(d - 1, slots - used, power, total, digits, code, limit, units);
        units = 10*units+1;
        total += power[d];
        digits += d;
        code += 1LL << (5 * d);
    }
    return answer;
}

long long solve(int width) {
    long long limit = 1, answer = 0;
    for (int i = 0; i < width; ++i) limit *= 10;
    std::vector<long long> power(10, 1);

    while (true) {
        for (int d = 2; d <= 9; ++d)
            power[d] = std::min(limit + 1, power[d] * d * d);
        if (power[2] > limit) return answer;
        answer += search(9, width, power, 0, 0, 0, limit);
    }
}

int main() {
    std::cout << solve(16) << '\n';
}
