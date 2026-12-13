#include <iostream>
#include <numeric>
#include <vector>
using namespace std;

int main() {
    // Store the units digit first so carries move to the next digit.
    vector<int> digits{1};
    for (int i = 0; i < 1000; ++i) {
        int carry = 0;
        for (int &digit : digits) {
            int value = 2 * digit + carry;
            digit     = value % 10;
            carry     = value / 10;
        }
        if (carry)
            digits.push_back(carry);
    }

    cout << accumulate(digits.begin(), digits.end(), 0) << '\n';
    return 0;
}
