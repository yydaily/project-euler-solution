#include <iostream>
#include <string_view>
using namespace std;

constexpr string_view belowTwenty[] = {
    "", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen",
};
constexpr string_view tens[] = {"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"};

size_t letterCount(int n) {
    if (n == 1000)
        return "one"sv.size() + "thousand"sv.size();

    size_t count = 0;
    if (n >= 100) {
        count = belowTwenty[n / 100].size() + "hundred"sv.size();
        n %= 100;
        if (n != 0)
            count += "and"sv.size();
    }

    if (n < 20)
        return count + belowTwenty[n].size();
    return count + tens[n / 10].size() + belowTwenty[n % 10].size();
}

int main() {
    size_t total = 0;
    for (int n = 1; n <= 1000; ++n)
        total += letterCount(n);
    cout << total << '\n';
    return 0;
}
